// The contract every reference integration must meet (INTEG-03 and on): a folder
// under examples/ that holds a compose.gaia.yaml joins the hero stack as one
// hardened service that sees only its own bundle, builds from its own folder
// against a pinned published client, and is run in CI by its own guide.
//
// The helper is tested on fixtures first, one known-bad case per rule, then on
// the repository. The second half runs each guide's real download command, which
// the guide runner otherwise replaces.
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { chmod, copyFile, mkdir, mkdtemp, readdir, readFile, rm, stat, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import { parse as parseYaml } from 'yaml'
import * as urls from '../scripts/check-urls.mjs'
import { exampleFiles } from '../scripts/lib/example-files.mjs'
import * as lib from '../scripts/lib/extract-commands.mjs'
import * as runner from '../scripts/run-guide.mjs'

const APP_DIR = fileURLToPath(new URL('..', import.meta.url))
const REPO_ROOT = path.resolve(APP_DIR, '..', '..')
const PAGES_DIR = path.join(APP_DIR, 'content', 'integrations')

const CLIENT_VARIABLES = ['GAIA_ADDRESS', 'GAIA_CA_CERT', 'GAIA_CLIENT_CERT', 'GAIA_CLIENT_KEY']
// Anything else (privileged, env_file, secrets, volumes_from, network_mode, ...)
// could widen what the container sees or may do.
const SERVICE_KEYS = ['build', 'user', 'cap_drop', 'security_opt', 'environment', 'volumes', 'ports', 'depends_on', 'restart', 'healthcheck']
const GO_CLIENT = 'github.com/stain-win/gaia/libs/go'
const NPM_CLIENT = '@stain-win/gaia-client'
const RUST_CLIENT = 'gaia-client'
// A Dockerfile command that fetches or compiles the project's dependencies.
const DEPENDENCY_STEP = /^RUN\b.*\b(go\s+(mod|build|get|install)|cargo|npm|pnpm|yarn)\b/

/** The overlay's problems: one hardened service that sees its own bundle only. */
function composeProblems(name, text) {
  const doc = parseYaml(text, { merge: true }) ?? {}
  const problems = []
  const extraTop = Object.keys(doc).filter((k) => k !== 'services')
  if (extraTop.length > 0) problems.push(`compose: top-level key ${extraTop.join(', ')} is not allowed`)
  const services = Object.keys(doc.services ?? {})
  if (services.length !== 1 || services[0] !== name) {
    problems.push(`compose: exactly one service named ${name} is required, found ${services.join(', ') || 'none'}`)
  }
  const service = doc.services?.[services[0]] ?? {}

  for (const key of Object.keys(service)) {
    if (!SERVICE_KEYS.includes(key)) problems.push(`compose: service key ${key} is not allowed`)
  }
  if (service.build !== `./${name}`) problems.push(`compose: build must be ./${name}`)
  if (service.user !== '${GAIA_UID}:${GAIA_GID}') problems.push('compose: user must be ${GAIA_UID}:${GAIA_GID}')
  if (!(service.cap_drop ?? []).includes('ALL')) problems.push('compose: cap_drop must drop ALL capabilities')
  if (!(service.security_opt ?? []).includes('no-new-privileges:true')) {
    problems.push('compose: security_opt must set no-new-privileges:true')
  }

  for (const port of service.ports ?? []) {
    const local = typeof port === 'object' ? port.host_ip === '127.0.0.1' : String(port).startsWith('127.0.0.1:')
    if (!local) problems.push(`compose: port ${JSON.stringify(port)} must be bound to 127.0.0.1`)
  }

  const volumes = service.volumes ?? []
  const [bundle] = volumes
  const ownBundle =
    volumes.length === 1 &&
    typeof bundle === 'object' &&
    bundle.type === 'bind' &&
    bundle.source === `./state/creds/${name}` &&
    bundle.read_only === true &&
    bundle.bind?.create_host_path === false
  if (!ownBundle) {
    problems.push(`compose: the only volume must be a read-only bind of ./state/creds/${name} with create_host_path: false`)
  }

  const environment = service.environment ?? {}
  const names = Array.isArray(environment) ? environment.map((e) => String(e).split('=')[0]) : Object.keys(environment)
  for (const variable of names) {
    if (!CLIENT_VARIABLES.includes(variable)) problems.push(`compose: environment may hold only the four GAIA_* names, found ${variable}`)
  }
  return problems
}

/** The Dockerfile's problems: the whole context before dependencies, and a health check. */
function dockerfileProblems(text) {
  const lines = text
    .replace(/\\\n/g, ' ')
    .split('\n')
    .map((l) => l.trim())
    .filter((l) => l !== '' && !l.startsWith('#'))
  const stages = []
  for (const line of lines) {
    if (/^FROM\s/i.test(line)) stages.push({ from: line, steps: [] })
    else stages.at(-1)?.steps.push(line)
  }
  const problems = []
  const build = stages.find((s) => /\sAS\s+build$/i.test(s.from))
  if (!build) {
    problems.push('Dockerfile: there is no stage named build')
  } else {
    const whole = build.steps.findIndex((l) => /^COPY\s+\.\s+\.\/?$/.test(l))
    const dependencies = build.steps.findIndex((l) => DEPENDENCY_STEP.test(l))
    if (whole === -1 || (dependencies !== -1 && dependencies < whole)) {
      problems.push('Dockerfile: the build stage must copy the whole context (COPY . .) before resolving dependencies')
    }
  }
  if (!stages.at(-1)?.steps.some((l) => /^HEALTHCHECK\s/.test(l) && !/^HEALTHCHECK\s+NONE/.test(l))) {
    problems.push('Dockerfile: the final stage has no HEALTHCHECK')
  }
  return problems
}

// A Next.js build copies .env files into its standalone output, and so into the
// final image. A Node project therefore keeps them out of the build context.
function ignoreProblems(files) {
  if (!files.has('package.json') || !files.has('.dockerignore')) return []
  const listed = files.get('.dockerignore').split('\n').some((l) => l.trim() === '.env*')
  return listed ? [] : ['files: .dockerignore does not list .env*, so a .env file reaches the image']
}

/** The manifest's problems: the published client at one exact version, not overridden. */
function pinProblems(files) {
  const goMod = files.get('go.mod')
  const cargo = files.get('Cargo.toml')
  const npm = files.get('package.json')
  const problems = []
  if (goMod === undefined && cargo === undefined && npm === undefined) {
    problems.push('pin: no go.mod, Cargo.toml or package.json pins the Gaia client')
  }
  if (goMod !== undefined) {
    const pinned = new RegExp(String.raw`^(require)?\s*${GO_CLIENT.replaceAll('.', '\\.')}\s+v\S+\s*$`, 'm')
    if (!pinned.test(goMod)) problems.push(`pin: go.mod does not require ${GO_CLIENT} at a version`)
    if (/^\s*replace\b/m.test(goMod)) problems.push('pin: go.mod has a replace directive')
    if (files.has('go.work')) problems.push('pin: go.work overrides the module')
  }
  if (cargo !== undefined) {
    const line = cargo.split('\n').find((l) => new RegExp(String.raw`^\s*${RUST_CLIENT}\s*=`).test(l)) ?? ''
    if (!/(=\s*|version\s*=\s*)"=\d+\.\d+\.\d+[^"]*"/.test(line)) {
      problems.push(`pin: Cargo.toml does not pin ${RUST_CLIENT} at an exact "=x.y.z"`)
    }
    if (/\b(path|git)\s*=/.test(line)) problems.push(`pin: Cargo.toml overrides ${RUST_CLIENT} with a path or git source`)
    if (/^\s*\[(patch|replace)\b/m.test(cargo)) problems.push('pin: Cargo.toml has a patch or replace section')
  }
  if (npm !== undefined) {
    const manifest = JSON.parse(npm)
    if (!/^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$/.test(manifest.dependencies?.[NPM_CLIENT] ?? '')) {
      problems.push(`pin: package.json does not pin ${NPM_CLIENT} at an exact version`)
    }
    if (JSON.stringify([manifest.overrides, manifest.resolutions]).includes(NPM_CLIENT)) {
      problems.push(`pin: package.json overrides ${NPM_CLIENT}`)
    }
  }
  return problems
}

/**
 * Every way one example folder breaks the contract.
 *
 * @param {{name: string, files: Map<string, string>, host: string, published: Set<string>,
 *          specs: {name: string, downloads: string[]}[]}} input
 *   `files` maps a path inside examples/<name> to its text, `published` holds
 *   the URL paths of urls.manifest, `specs` the guide specs with the download
 *   keys their pages use
 * @returns {string[]}
 */
export function exampleProblems({ name, files, host, published, specs }) {
  const problems = []
  for (const required of ['compose.gaia.yaml', 'Dockerfile', '.gitignore', '.dockerignore']) {
    if (!files.has(required)) problems.push(`files: ${required} is missing`)
  }
  if (files.has('compose.gaia.yaml')) problems.push(...composeProblems(name, files.get('compose.gaia.yaml')))
  if (files.has('Dockerfile')) problems.push(...dockerfileProblems(files.get('Dockerfile')))
  problems.push(...pinProblems(files))
  problems.push(...ignoreProblems(files))

  const escaped = host.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  for (const [file, text] of files) {
    // A URL ends at whitespace, a closing bracket or a quote; sentence punctuation after it is not part of it.
    for (const match of text.matchAll(new RegExp(String.raw`${escaped}(?=[/\s)\x60'"<>.,;:#?]|$)[^\s)\x60'"<>]*`, 'g'))) {
      const url = match[0].replace(/[.,;:]+$/, '')
      const target = url.slice(host.length).replace(/[#?].*$/, '').replace(/\.md$/, '') || '/'
      if (!published.has(target)) problems.push(`url: ${file} links ${url}, which is not in urls.manifest`)
    }
  }

  const run = specs.some((s) => s.name.startsWith('integration-') && s.downloads.includes(`example/${name}`))
  if (!run) problems.push(`spec: no integration-* spec runs a page with a download step for example/${name}`)
  return problems
}

const HOST = 'https://stain-win.github.io'

const goodFiles = () =>
  new Map(
    Object.entries({
      'compose.gaia.yaml': [
        '# See https://stain-win.github.io/integrations/demo.',
        'services:',
        '  demo:',
        '    build: ./demo',
        '    user: "${GAIA_UID}:${GAIA_GID}"',
        '    cap_drop: [ALL]',
        '    security_opt: ["no-new-privileges:true"]',
        '    environment:',
        '      GAIA_ADDRESS: "daemon:50051"',
        '    volumes:',
        '      - type: bind',
        '        source: ./state/creds/demo',
        '        target: /creds',
        '        read_only: true',
        '        bind: { create_host_path: false }',
        '    ports: ["127.0.0.1:8099:8080"]',
        ''
      ].join('\n'),
      Dockerfile: [
        'FROM golang AS build',
        'COPY . .',
        'RUN go build -o /out/demo .',
        'FROM alpine',
        'HEALTHCHECK CMD true',
        ''
      ].join('\n'),
      '.gitignore': '/demo\n',
      '.dockerignore': '.git\n.env*\n',
      'go.mod': `module example.com/demo\n\nrequire ${GO_CLIENT} v0.0.1\n`
    })
  )

const fixture = (change = () => {}) => {
  const input = {
    name: 'demo',
    files: goodFiles(),
    host: HOST,
    published: new Set(['/integrations/demo']),
    specs: [{ name: 'integration-demo', downloads: ['example/demo'] }]
  }
  change(input)
  return exampleProblems(input)
}

const edit = (file, from, to) => (input) => {
  const text = input.files.get(file)
  assert.ok(text.includes(from), `the fixture ${file} holds ${from}`)
  input.files.set(file, text.replace(from, to))
}

const withManifest = (file, text) => (input) => {
  input.files.delete('go.mod')
  input.files.set(file, text)
}

test('the contract helper accepts a good example of each client language', () => {
  assert.deepEqual(fixture(), [])
  assert.deepEqual(fixture(withManifest('Cargo.toml', '[dependencies]\ngaia-client = "=0.0.2"\n')), [])
  assert.deepEqual(fixture(withManifest('package.json', `{"dependencies":{"${NPM_CLIENT}":"0.0.2"}}`)), [])
})

const compose = (from, to) => edit('compose.gaia.yaml', from, to)
const BAD = [
  ['a second service', compose('services:\n', 'services:\n  extra: {}\n'), /exactly one service named demo/],
  ['another service name', compose('  demo:', '  other:'), /exactly one service named demo/],
  ['a top-level key', compose('services:', 'volumes: {}\nservices:'), /top-level key volumes/],
  ['a privileged service', compose('    build:', '    privileged: true\n    build:'), /service key privileged/],
  ['another build context', compose('build: ./demo', 'build: .'), /build must be/],
  ['a fixed user', compose('"${GAIA_UID}:${GAIA_GID}"', '"0:0"'), /user must be/],
  ['capabilities kept', compose('cap_drop: [ALL]', 'cap_drop: [NET_RAW]'), /cap_drop/],
  ['new privileges allowed', compose('no-new-privileges:true', 'no-new-privileges:false'), /no-new-privileges/],
  ['a port on every interface', compose('127.0.0.1:8099:8080', '8099:8080'), /bound to 127\.0\.0\.1/],
  ['the whole creds folder', compose('source: ./state/creds/demo', 'source: ./state/creds'), /only volume/],
  ['the daemon folder too', compose('    ports:', '      - ./state/etc:/etc/gaia:ro\n    ports:'), /only volume/],
  ['a writable bundle', compose('read_only: true', 'read_only: false'), /only volume/],
  ['a bind that creates the folder', compose('create_host_path: false', 'create_host_path: true'), /only volume/],
  ['another variable', compose('      GAIA_ADDRESS:', '      DATABASE_URL: x\n      GAIA_ADDRESS:'), /found DATABASE_URL/],
  ['no .gitignore', (i) => i.files.delete('.gitignore'), /\.gitignore is missing/],
  ['no .dockerignore', (i) => i.files.delete('.dockerignore'), /\.dockerignore is missing/],
  ['no Dockerfile', (i) => i.files.delete('Dockerfile'), /Dockerfile is missing/],
  ['no build stage', edit('Dockerfile', ' AS build', ''), /no stage named build/],
  ['dependencies before the context', edit('Dockerfile', 'COPY . .', 'COPY go.mod ./\nRUN go mod download\nCOPY . .'), /before resolving dependencies/],
  ['no health check', edit('Dockerfile', 'HEALTHCHECK CMD true\n', ''), /no HEALTHCHECK/],
  ['no manifest', (i) => i.files.delete('go.mod'), /no go\.mod, Cargo\.toml or package\.json/],
  ['no client requirement', edit('go.mod', GO_CLIENT, 'example.com/other'), /does not require/],
  ['a replace directive', edit('go.mod', 'module example.com/demo\n', `module example.com/demo\nreplace ${GO_CLIENT} => ../libs/go\n`), /replace directive/],
  ['a workspace file', (i) => i.files.set('go.work', 'go 1.26.0\nuse ../../libs/go\n'), /go\.work overrides/],
  ['a loose crate version', withManifest('Cargo.toml', '[dependencies]\ngaia-client = "0.0.2"\n'), /exact "=x\.y\.z"/],
  ['a crate path', withManifest('Cargo.toml', '[dependencies]\ngaia-client = { version = "=0.0.2", path = "x" }\n'), /path or git/],
  ['a crate patch', withManifest('Cargo.toml', '[dependencies]\ngaia-client = "=0.0.2"\n[patch.crates-io]\n'), /patch or replace/],
  ['a loose npm version', withManifest('package.json', `{"dependencies":{"${NPM_CLIENT}":"^0.0.2"}}`), /exact version/],
  ['an npm override', withManifest('package.json', `{"dependencies":{"${NPM_CLIENT}":"0.0.2"},"overrides":{"${NPM_CLIENT}":"file:x"}}`), /overrides/],
  ['an unpublished docs URL', (i) => i.published.clear(), /not in urls\.manifest/],
  ['env files in a Node build context', (i) => {
    withManifest('package.json', `{"dependencies":{"${NPM_CLIENT}":"0.0.2"}}`)(i)
    edit('.dockerignore', '.env*\n', '')(i)
  }, /does not list \.env\*/],
  ['no spec', (i) => (i.specs = []), /no integration-\* spec/],
  ['a spec with another name', (i) => (i.specs[0].name = 'demo'), /no integration-\* spec/]
]

test('the contract helper reports each way an example can break it', async (t) => {
  for (const [what, change, problem] of BAD) {
    await t.test(what, () => {
      const problems = fixture(change)
      assert.ok(problems.some((p) => problem.test(p)), `${problem} in ${JSON.stringify(problems)}`)
    })
  }
})

/** The examples of the repository: the folders under examples/ that hold a compose.gaia.yaml. */
async function exampleNames() {
  const entries = await readdir(path.join(REPO_ROOT, 'examples'), { withFileTypes: true })
  const names = []
  for (const entry of entries.filter((e) => e.isDirectory())) {
    const inside = await readdir(path.join(REPO_ROOT, 'examples', entry.name))
    if (inside.includes('compose.gaia.yaml')) names.push(entry.name)
  }
  return names.sort()
}

/** The download keys a page's blocks name. */
const downloadKeys = (blocks) =>
  blocks.flatMap((block) => {
    const line = block.code.split('\n')[2] ?? ''
    return /^# step: download /.test(line) ? Object.keys(lib.parseDownload(line)) : []
  })

test('every example in the repository meets the contract', async () => {
  const names = await exampleNames()
  assert.ok(names.length > 0, 'at least one folder under examples/ holds a compose.gaia.yaml')
  const site = JSON.parse(await readFile(path.join(APP_DIR, 'generated', 'site.json'), 'utf8'))
  const manifest = urls.parseManifest(await readFile(path.join(APP_DIR, 'urls.manifest'), 'utf8'))
  const published = new Set(manifest.urls.map((u) => u.url))
  const specs = []
  for (const { name, sourcePath } of await runner.loadSpecs()) {
    const page = await readFile(sourcePath, 'utf8')
    specs.push({ name, downloads: sourcePath.endsWith('.md') ? downloadKeys(lib.runnableBlocks(page, sourcePath)) : [] })
  }

  for (const name of names) {
    const files = new Map()
    for (const file of exampleFiles(name, REPO_ROOT)) {
      files.set(file, await readFile(path.join(REPO_ROOT, 'examples', name, file), 'utf8'))
    }
    assert.deepEqual(exampleProblems({ name, files, host: site.defaultDocsHost, published, specs }), [], `examples/${name}`)
  }
})

// Stands in for `curl`: it records the URL and delivers the prepared archive.
const CURL_STUB = `#!/usr/bin/env bash
out=""
while [ $# -gt 0 ]; do
  case "$1" in
    -o) out="$2"; shift 2 ;;
    -*) shift ;;
    *) printf '%s\\n' "$1" >> "$STUB_LOG"; shift ;;
  esac
done
if [ -n "$out" ]; then cp "$STUB_ARCHIVE" "$out"; else cat "$STUB_ARCHIVE"; fi
`

/** Every file below a directory, as sorted relative paths. */
async function filesBelow(dir, prefix = '') {
  const found = []
  for (const entry of await readdir(path.join(dir, prefix), { withFileTypes: true })) {
    const rel = prefix === '' ? entry.name : `${prefix}/${entry.name}`
    if (entry.isDirectory()) found.push(...(await filesBelow(dir, rel)))
    else found.push(rel)
  }
  return found.sort()
}

/** A gzip tarball of the repository's current examples under one top-level folder, as GitHub serves a ref. */
async function sourceArchive(dir, top, names) {
  const root = path.join(dir, 'staging', top)
  const entries = names.flatMap((name) => exampleFiles(name, REPO_ROOT).map((f) => `examples/${name}/${f}`))
  for (const rel of [...entries, 'README.md']) {
    const to = path.join(root, rel)
    await mkdir(path.dirname(to), { recursive: true })
    await copyFile(path.join(REPO_ROOT, rel), to)
    await chmod(to, (await stat(path.join(REPO_ROOT, rel))).mode & 0o777)
  }
  const archive = path.join(dir, `${top}.tar.gz`)
  // COPYFILE_DISABLE keeps macOS tar from adding files GitHub's archive never has.
  const packed = spawnSync('tar', ['-czf', archive, '-C', path.join(dir, 'staging'), top], {
    env: { ...process.env, COPYFILE_DISABLE: '1' },
    encoding: 'utf8'
  })
  assert.equal(packed.status, 0, packed.stderr)
  return archive
}

test('each integration page downloads its example from a branch or tag archive and never overwrites', async (t) => {
  const names = await exampleNames()
  const downloads = []
  for (const page of (await readdir(PAGES_DIR)).filter((f) => f.endsWith('.md'))) {
    const blocks = lib.runnableBlocks(await readFile(path.join(PAGES_DIR, page), 'utf8'), page)
    for (const block of blocks) {
      for (const key of downloadKeys([block])) {
        downloads.push({ page, block, name: key.slice('example/'.length), dest: lib.parseDownload(block.code.split('\n')[2])[key] })
      }
    }
  }
  assert.deepEqual(downloads.map((d) => d.name).sort(), names, 'one download step per example')

  for (const { page, block, name, dest } of downloads) {
    // GitHub names the top folder after the branch, or after the tag without its v.
    for (const top of ['gaia-main', 'gaia-1.2.3']) {
      await t.test(`${page} with a ${top} archive`, async () => {
        const dir = await mkdtemp(path.join(os.tmpdir(), 'gaia-download-'))
        try {
          const bin = path.join(dir, 'bin')
          await mkdir(bin, { recursive: true })
          await writeFile(path.join(bin, 'curl'), CURL_STUB, { mode: 0o755 })
          const cwd = path.join(dir, block.code.split('\n')[0].slice('cd ~/'.length))
          await mkdir(cwd, { recursive: true })
          const log = path.join(dir, 'curl.log')
          const env = {
            ...process.env,
            HOME: dir,
            PATH: `${bin}${path.delimiter}${process.env.PATH}`,
            STUB_LOG: log,
            STUB_ARCHIVE: await sourceArchive(dir, top, names)
          }
          const run = () => spawnSync('bash', ['-euo', 'pipefail', '-c', block.code], { env, cwd: dir, encoding: 'utf8' })

          const first = run()
          assert.equal(first.status, 0, first.stderr)
          assert.match(await readFile(log, 'utf8'), /^https:\/\/github\.com\/stain-win\/gaia\/archive\/[^/\s]+\.tar\.gz\n$/)
          const placed = path.join(cwd, dest)
          const wanted = exampleFiles(name, REPO_ROOT)
          assert.deepEqual(await filesBelow(placed), wanted)
          for (const file of wanted) {
            const source = await readFile(path.join(REPO_ROOT, 'examples', name, file))
            assert.ok(source.equals(await readFile(path.join(placed, file))), `${file} is unchanged`)
          }

          const second = run()
          assert.notEqual(second.status, 0, 'a second run must refuse')
          assert.match(second.stderr, /already exists/)
          assert.deepEqual(await filesBelow(placed), wanted)
        } finally {
          await rm(dir, { recursive: true, force: true })
        }
      })
    }
  }
})
