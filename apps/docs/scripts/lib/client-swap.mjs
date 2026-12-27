// The client swap (D-02). A reference integration runs twice: as committed, with
// the published Gaia client, and with only that dependency replaced by this
// repository's libs/. A swap that silently does nothing would make the second
// run a copy of the first, so every run also proves which client the image was
// built with.
//
// RECIPES is keyed by the `lang` of a spec's `client` key. A recipe has:
//   files                  what makes the client project complete
//   pin(repoRoot)          the exact published version the manifests require
//   swap(dir, repoRoot)    point the project in `dir` at libs/
//   proof(dir, tag)        what the image built from `dir` was built with
// Every tool is called with an argument array through `run(command, args,
// { cwd, env })`, which the runner replaces with one that obeys its deadline.
import { spawn } from 'node:child_process'
import { copyFile, mkdir, readFile, stat } from 'node:fs/promises'
import path from 'node:path'
import { repoFiles } from './example-files.mjs'

const GO_MODULE = 'github.com/stain-win/gaia/libs/go'
// Inside the client project, so `COPY . .` in its Dockerfile takes it along.
const GO_LOCAL = './.libs/go'
const GO_MANIFESTS = ['examples/go-service/go.mod', 'deploy/docker/app/go.mod']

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
    for (const file of repoFiles('libs/go', repoRoot)) {
      const to = path.join(dir, GO_LOCAL, file)
      await mkdir(path.dirname(to), { recursive: true })
      await copyFile(path.join(repoRoot, 'libs', 'go', file), to)
    }
    // The runner's own environment, not the blocks': their HOME is the sandbox,
    // and a module cache there is read-only and could not be removed.
    const options = { cwd: dir, env: { ...process.env, GOWORK: 'off' } }
    await must(run, 'go', ['mod', 'edit', `-replace=${GO_MODULE}=${GO_LOCAL}`], options)
    await must(run, 'go', ['mod', 'tidy'], options)
    return `${GO_MODULE} => ${GO_LOCAL} (a copy of libs/go)`
  },

  /**
   * Build the Dockerfile's `build` stage from the project directory (the layers
   * of the page's own build, so it costs little) and read the binary in it. The
   * tag belongs to this call and is removed again.
   */
  async proof(dir, tag, { run = runTool } = {}) {
    const options = { cwd: dir, env: process.env }
    await must(run, 'docker', ['build', '--load', '--target', 'build', '-t', tag, '.'], options)
    try {
      return goClientSource(await must(run, 'docker', ['run', '--rm', '--network', 'none', tag, 'go', 'version', '-m', '/out'], options))
    } finally {
      await run('docker', ['rmi', tag], options)
    }
  }
}

export const RECIPES = { go }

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
