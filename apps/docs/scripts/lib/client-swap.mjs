// The client swap (D-02). A reference integration runs twice: as committed, with
// the published Gaia client, and with only that dependency replaced by this
// repository's libs/. A swap that silently does nothing would make the second
// run a copy of the first, so every run also proves which client the image was
// built with. The run against libs/ also has to show that its Compose service
// ran an image built after the swap (imageProblem).
//
// RECIPES is keyed by the `lang` of a spec's `client` key. A recipe has:
//   files                  what makes the client project complete
//   pin(repoRoot)          the exact published version the manifests require
//   swap(dir, repoRoot)    point the project in `dir` at libs/
//   proof(dir, tag)        what the image built from `dir` was built with
// Every tool is called with an argument array through `run(command, args,
// { cwd, env })`, which the runner replaces with one that obeys its deadline.
import { spawn } from 'node:child_process'
import { copyFile, mkdir, mkdtemp, readFile, rm, stat, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import { repoFiles } from './example-files.mjs'

const GO_MODULE = 'github.com/stain-win/gaia/libs/go'
// Inside the client project, so `COPY . .` in its Dockerfile takes it along.
const GO_LOCAL = './.libs/go'
const GO_MANIFESTS = ['examples/go-service/go.mod', 'deploy/docker/app/go.mod']

const RUST_CRATE = 'gaia-client'
// Relative to the client project, so `COPY . .` in its Dockerfile takes it along.
const RUST_LOCAL = '.libs/gaia-client'
const RUST_MANIFEST = 'examples/rust-actix/Cargo.toml'

const NPM_CLIENT = '@stain-win/gaia-client'
// Relative to the client project, so `COPY . .` in its Dockerfile takes it along.
const JS_LOCAL = '.libs'
const JS_MANIFEST = 'examples/nextjs/package.json'
// The version the copy of libs/js is packed as: 0.0.0-local.g<short commit>. The
// `g` keeps a commit of digits only from being read, and rewritten, as a number.
const JS_STAMP = '0.0.0-local.'
// Run in the build stage: the installed version and the lock file's source for it.
const JS_REPORT = [
  "const lock = require('./package-lock.json')",
  `JSON.stringify({ installed: require('./node_modules/${NPM_CLIENT}/package.json').version,`,
  `  resolved: lock.packages['node_modules/${NPM_CLIENT}']?.resolved })`
].join('\n')

/** Run a command to completion: `{ code, output }`, standard output and error together. */
function runTool(command, args, { cwd, env = process.env }) {
  return new Promise((resolve) => {
    const child = spawn(command, args, { cwd, env, stdio: ['ignore', 'pipe', 'pipe'] })
    const chunks = []
    child.stdout.on('data', (d) => chunks.push(d.toString()))
    child.stderr.on('data', (d) => chunks.push(d.toString()))
    child.on('error', (err) => resolve({ code: 127, output: err.message }))
    child.on('close', (code) => resolve({ code, output: chunks.join('') }))
  })
}

/** `run`, but a non-zero exit throws with the command and the end of its output. */
async function must(run, command, args, options) {
  const r = await run(command, args, options)
  if (r.code !== 0) {
    const end = r.output.trim().split('\n').slice(-20).join('\n')
    throw new Error(`${command} ${args.join(' ')} exited ${r.code}: ${end}`)
  }
  return r.output
}

/**
 * What `go version -m` says about the Gaia client in one binary. A plain module
 * line with its checksum is the published client; a module line followed by a
 * replacement into .libs is this repository's. Anything else throws.
 *
 * @param {string} buildInfo output of `go version -m`
 * @returns {{source: 'published' | 'local', version: string, evidence: string}}
 */
export function goClientSource(buildInfo) {
  const lines = buildInfo.split('\n')
  const found = lines.flatMap((line, i) => (line.startsWith(`\tdep\t${GO_MODULE}\t`) ? [i] : []))
  if (found.length !== 1) {
    throw new Error(`client proof: expected one ${GO_MODULE} line in the build information, found ${found.length}`)
  }
  const [, , , version, sum] = lines[found[0]].split('\t')
  const next = lines[found[0] + 1] ?? ''
  const shown = (line) => line.trim().replace(/\t+/g, ' ')
  if (next.startsWith('\t=>\t')) {
    const target = next.split('\t')[2]
    if (target !== GO_LOCAL) {
      throw new Error(`client proof: the client is replaced by ${JSON.stringify(target)}, not by ${GO_LOCAL}`)
    }
    return { source: 'local', version, evidence: `${shown(lines[found[0]])} ${shown(next)}` }
  }
  if (!sum?.startsWith('h1:')) {
    throw new Error(`client proof: the client line has no checksum and no replacement: ${shown(lines[found[0]])}`)
  }
  return { source: 'published', version, evidence: shown(lines[found[0]]) }
}

/**
 * What `cargo tree -i gaia-client` says about the client in one build. A bare
 * version is the published crate; a path into .libs is this repository's. A
 * patch that Cargo ignored only warns, exits 0 and leaves the bare version, so
 * it reads as published. Anything else throws.
 *
 * @param {string} tree output of `cargo tree`, warnings included
 * @returns {{source: 'published' | 'local', version: string, evidence: string}}
 */
export function rustClientSource(tree) {
  const found = tree.split('\n').filter((line) => line.startsWith(`${RUST_CRATE} v`))
  if (found.length !== 1) {
    throw new Error(`client proof: expected one ${RUST_CRATE} line in the dependency tree, found ${found.length}`)
  }
  const evidence = found[0].trim()
  const [, version, origin] = evidence.match(/^\S+ v(\S+)(?: \((.+)\))?$/) ?? []
  if (version === undefined) throw new Error(`client proof: unreadable dependency line: ${evidence}`)
  if (origin === undefined) return { source: 'published', version, evidence }
  if (origin.endsWith(`/${RUST_LOCAL}`)) return { source: 'local', version, evidence }
  throw new Error(`client proof: the client comes from ${JSON.stringify(origin)}, not from ${RUST_LOCAL}`)
}

/** The exact version a Cargo manifest requires of the client, without the `=`. */
export function cargoPin(manifest, file) {
  const found = manifest.match(/^gaia-client\s*=\s*(?:"([^"]*)"|\{[^}]*?\bversion\s*=\s*"([^"]*)")/m)
  if (!found) throw new Error(`${file} does not require ${RUST_CRATE}`)
  const required = found[1] ?? found[2]
  const exact = required.match(/^=(\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?)$/)
  if (!exact) throw new Error(`${file} requires ${RUST_CRATE} ${JSON.stringify(required)}, not an exact "=x.y.z"`)
  return exact[1]
}

/** `manifest` with the version of its `[package]` table, and no other, set to `version`. */
export function withPackageVersion(manifest, version) {
  let table = ''
  let replaced = 0
  const lines = manifest.split('\n').map((line) => {
    table = line.match(/^\[+([^\]]+)\]/)?.[1] ?? table
    if (table !== 'package' || !/^version\s*=\s*"[^"]*"/.test(line)) return line
    replaced += 1
    return `version = "${version}"`
  })
  if (replaced !== 1) throw new Error(`expected one version line in [package], found ${replaced}`)
  return lines.join('\n')
}

/**
 * What the build stage says about the client: the version of the installed
 * package and where the lock file took it from. The published client is an x.y.z
 * from the npm registry; this repository's is a stamped version from a tarball in
 * .libs. Anything else, such as the unstamped version of libs/js, throws.
 *
 * @param {string} report what JS_REPORT printed, warnings included
 * @returns {{source: 'published' | 'local', version: string, evidence: string}}
 */
export function jsClientSource(report) {
  const found = report.split('\n').filter((line) => line.startsWith('{'))
  if (found.length !== 1) throw new Error(`client proof: expected one report of the installed client, found ${found.length}`)
  const { installed, resolved } = JSON.parse(found[0])
  const evidence = `${NPM_CLIENT} ${installed} from ${resolved}`
  const release = /^\d+\.\d+\.\d+$/.test(installed)
  if (release && resolved?.startsWith(`https://registry.npmjs.org/${NPM_CLIENT}/-/`)) {
    return { source: 'published', version: installed, evidence }
  }
  if (installed?.startsWith(JS_STAMP) && resolved?.startsWith(`file:${JS_LOCAL}/`)) {
    return { source: 'local', version: installed, evidence }
  }
  throw new Error(`client proof: neither the published client nor a stamped copy of libs/js: ${evidence}`)
}

/** The exact version a package.json requires of the client. */
export function npmPin(manifest, file) {
  const required = JSON.parse(manifest).dependencies?.[NPM_CLIENT]
  if (required === undefined) throw new Error(`${file} does not require ${NPM_CLIENT}`)
  if (!/^\d+\.\d+\.\d+$/.test(required)) {
    throw new Error(`${file} requires ${NPM_CLIENT} ${JSON.stringify(required)}, not an exact x.y.z`)
  }
  return required
}

/**
 * Why a proof is not the one the run needs, or null.
 *
 * @param {{source: string, version: string}} proof
 * @param {{local: boolean, pin: string}} expected  `local` for a swapped run
 */
export function proofProblem(proof, { local, pin }) {
  if (local) {
    return proof.source === 'local' ? null : `the run against libs/ was built with the published client ${proof.version}`
  }
  if (proof.source !== 'published') return 'the run with the published client was built with libs/'
  return proof.version === pin ? null : `the image was built with client ${proof.version}, but the pinned version is ${pin}`
}

const IMAGE_ID = /^sha256:[0-9a-f]{64}$/
const CONTAINER_ID = /^[0-9a-f]{64}$/

/**
 * The images of one Compose service of a run, found by the labels Compose sets:
 * `built`, the images built for it, and `ran`, the image of each of its
 * containers (one-off `compose run` containers aside) with the Compose project
 * that image says built it. A read that fails throws: unknown is not "none".
 *
 * @returns {Promise<{built: string[], ran: {image: string, project: string}[]}>}
 */
export async function serviceImages(project, service, { run = runTool } = {}) {
  const options = { cwd: os.tmpdir(), env: process.env }
  const docker = (...args) => must(run, 'docker', args, options)
  // Only lines that are ids count: a warning on standard error is in the output too.
  const ids = (output, id) => output.split('\n').map((line) => line.trim()).filter((line) => id.test(line))
  const filters = [`label=com.docker.compose.project=${project}`, `label=com.docker.compose.service=${service}`]
  const labels = filters.flatMap((filter) => ['--filter', filter])

  const built = ids(await docker('image', 'ls', '--no-trunc', '-q', ...labels), IMAGE_ID)
  const containers = ids(
    await docker('ps', '-a', '-q', '--no-trunc', ...labels, '--filter', 'label=com.docker.compose.oneoff=False'),
    CONTAINER_ID
  )
  const ran = []
  for (const container of containers) {
    const [image] = ids(await docker('inspect', '--type', 'container', '--format', '{{.Image}}', container), IMAGE_ID)
    if (image === undefined) throw new Error(`client proof: the image of container ${container} is unreadable`)
    const origin = await docker('image', 'inspect', '--format', '{{index .Config.Labels "com.docker.compose.project"}}', image)
    ran.push({ image, project: origin.trim().split('\n').pop() })
  }
  return { built, ran }
}

/**
 * Why the image a service ran does not show that the swapped client was run, or
 * null (D-25). The proof reads a fresh build of the folder, so it says nothing
 * about the image the page ran. That image has to be one this run's Compose
 * project built after the swap: none that was there at the swap. Creation times
 * cannot tell, because a build from the cache keeps the time of its first build.
 *
 * @param {{project: string, service: string, atSwap: object | null, atEnd: object}} images
 *   two results of `serviceImages`; `atSwap` is null when that read failed
 */
export function imageProblem({ project, service, atSwap, atEnd }) {
  if (atSwap === null) return `the images of the service ${service} before the swap could not be read`
  const [first] = atEnd.ran
  if (first === undefined) {
    return `no container of the service ${service} exists at the end, so nothing shows which image the page ran`
  }
  if (atEnd.ran.some(({ image }) => image !== first.image)) return `the containers of the service ${service} run different images`
  if (atSwap.built.includes(first.image) || atSwap.ran.some(({ image }) => image === first.image)) {
    return `the page started the service ${service} from an image built before the swap`
  }
  if (first.project !== project) return `the image the service ${service} ran was not built by this run's Compose project`
  return null
}

/**
 * Build the Dockerfile's `build` stage from the project directory (the layers of
 * the page's own build, so it costs little) and run `command` in it. The tag
 * belongs to this call and is removed again.
 */
async function inBuildStage(dir, tag, command, run) {
  const options = { cwd: dir, env: process.env }
  await must(run, 'docker', ['build', '--load', '--target', 'build', '-t', tag, '.'], options)
  try {
    return await must(run, 'docker', ['run', '--rm', '--network', 'none', tag, ...command], options)
  } finally {
    await run('docker', ['rmi', tag], options)
  }
}

/** Copy this checkout's libs/<lib> to `to`. */
async function copyLibrary(lib, repoRoot, to) {
  for (const file of repoFiles(`libs/${lib}`, repoRoot)) {
    const dest = path.join(to, file)
    await mkdir(path.dirname(dest), { recursive: true })
    await copyFile(path.join(repoRoot, 'libs', lib, file), dest)
  }
}

const go = {
  files: ['go.mod', 'main.go', 'Dockerfile'],

  /** The one version both Go programs require; they must not differ. */
  async pin(repoRoot) {
    const versions = []
    for (const file of GO_MANIFESTS) {
      const text = await readFile(path.join(repoRoot, file), 'utf8')
      const found = text.match(new RegExp(String.raw`^(?:require)?\s*${GO_MODULE.replaceAll('.', '\\.')}\s+(v\S+)`, 'm'))
      if (!found) throw new Error(`${file} does not require ${GO_MODULE}`)
      versions.push(found[1])
    }
    if (new Set(versions).size !== 1) {
      throw new Error(`${GO_MANIFESTS.join(' and ')} differ: they require ${GO_MODULE} ${versions.join(' and ')}`)
    }
    return versions[0]
  },

  async swap(dir, repoRoot, { run = runTool } = {}) {
    await copyLibrary('go', repoRoot, path.join(dir, GO_LOCAL))
    // The runner's own environment, not the blocks': their HOME is the sandbox,
    // and a module cache there is read-only and could not be removed.
    const options = { cwd: dir, env: { ...process.env, GOWORK: 'off' } }
    await must(run, 'go', ['mod', 'edit', `-replace=${GO_MODULE}=${GO_LOCAL}`], options)
    await must(run, 'go', ['mod', 'tidy'], options)
    return `${GO_MODULE} => ${GO_LOCAL} (a copy of libs/go)`
  },

  /** Read the client out of the binary in the build stage. */
  async proof(dir, tag, { run = runTool } = {}) {
    return goClientSource(await inBuildStage(dir, tag, ['go', 'version', '-m', '/out'], run))
  }
}

const rust = {
  files: ['Cargo.toml', 'Cargo.lock', 'src/main.rs', 'Dockerfile'],

  async pin(repoRoot) {
    return cargoPin(await readFile(path.join(repoRoot, RUST_MANIFEST), 'utf8'), RUST_MANIFEST)
  },

  /**
   * Patch crates.io with a copy of libs/rust. Cargo ignores a patch whose version
   * does not match the requirement, so the copy takes the pinned version first.
   */
  async swap(dir, repoRoot, { run = runTool } = {}) {
    const manifest = path.join(dir, 'Cargo.toml')
    const project = await readFile(manifest, 'utf8')
    const version = cargoPin(project, 'Cargo.toml')
    await copyLibrary('rust', repoRoot, path.join(dir, RUST_LOCAL))
    const copy = path.join(dir, RUST_LOCAL, 'Cargo.toml')
    await writeFile(copy, withPackageVersion(await readFile(copy, 'utf8'), version))
    await writeFile(manifest, `${project}\n[patch.crates-io]\n${RUST_CRATE} = { path = "${RUST_LOCAL}" }\n`)
    // The image builds with --locked, so the lock file has to name the copy.
    await must(run, 'cargo', ['update', '-p', RUST_CRATE], { cwd: dir, env: process.env })
    return `${RUST_CRATE} => ${RUST_LOCAL} (a copy of libs/rust as version ${version})`
  },

  /** Ask Cargo in the build stage which client the locked graph holds. */
  async proof(dir, tag, { run = runTool } = {}) {
    const command = ['cargo', 'tree', '--locked', '--offline', '-i', RUST_CRATE]
    return rustClientSource(await inBuildStage(dir, tag, command, run))
  }
}

const js = {
  files: ['package.json', 'package-lock.json', 'Dockerfile'],

  async pin(repoRoot) {
    return npmPin(await readFile(path.join(repoRoot, JS_MANIFEST), 'utf8'), JS_MANIFEST)
  },

  /**
   * Pack a stamped copy of libs/js into the project and point the manifest and
   * the lock file at it. Nothing is installed here: the image's own `npm ci`
   * does that. The copy is built outside the project, so `COPY . .` takes the
   * tarball alone.
   */
  async swap(dir, repoRoot, { run = runTool } = {}) {
    const env = process.env
    const commit = (await must(run, 'git', ['rev-parse', '--short', 'HEAD'], { cwd: repoRoot, env })).trim()
    const version = `${JS_STAMP}g${commit}`
    const tarball = `${JS_LOCAL}/stain-win-gaia-client-${version}.tgz`
    const npm = (cwd, ...args) => must(run, 'npm', args, { cwd, env })
    const quiet = ['--no-fund', '--no-audit']
    const work = await mkdtemp(path.join(os.tmpdir(), 'gaia-swap-js-'))
    try {
      await copyLibrary('js', repoRoot, work)
      await npm(work, 'ci', '--ignore-scripts', ...quiet)
      await npm(work, 'version', version, '--no-git-tag-version')
      await npm(work, 'run', 'build')
      await mkdir(path.join(dir, JS_LOCAL), { recursive: true })
      await npm(work, 'pack', '--ignore-scripts', '--pack-destination', path.join(dir, JS_LOCAL))
    } finally {
      await rm(work, { recursive: true, force: true })
    }
    await npm(dir, 'install', `./${tarball}`, '--package-lock-only', '--ignore-scripts', '--save-exact', ...quiet)
    return `${NPM_CLIENT} => ${tarball} (libs/js packed as version ${version})`
  },

  /** Read the installed version and the lock file's source in the build stage. */
  async proof(dir, tag, { run = runTool } = {}) {
    return jsClientSource(await inBuildStage(dir, tag, ['node', '-p', JS_REPORT], run))
  }
}

export const RECIPES = { go, rust, js }

/** Whether every file the recipe needs is in `dir`. A page may write them one by one. */
export async function isComplete(dir, recipe) {
  for (const file of recipe.files) {
    try {
      await stat(path.join(dir, file))
    } catch {
      return false
    }
  }
  return true
}
