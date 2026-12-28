// The client swap (D-02): the same page is run with the published client and
// with this repository's libs/, and the runner proves which one was built.
// Nothing here needs Go or Docker: every tool call is replaced, and the build
// information is text copied from real `go version -m` output.
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { existsSync } from 'node:fs'
import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'
import * as extract from '../scripts/lib/extract-commands.mjs'
import * as runner from '../scripts/run-guide.mjs'

const APP_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const REPO_ROOT = path.resolve(APP_DIR, '..', '..')
const RUN_GUIDE = path.join(APP_DIR, 'scripts', 'run-guide.mjs')

// Loaded inside each test, so a missing module fails that test and no other.
const swapModule = () => import('../scripts/lib/client-swap.mjs')

const MODULE = 'github.com/stain-win/gaia/libs/go'
const PIN = 'v0.0.0-20261223150011-ac493a6bf89c'

const spec = (client) => ({
  source: 'content/x.md',
  env: 'dir',
  after: [],
  teardown: '',
  timeout_seconds: 60,
  ...(client === undefined ? {} : { client })
})

// --- the spec key ---

test('a spec may declare client { lang, dir }', () => {
  const declared = { lang: 'go', dir: '~/gaia-compose/go-service' }
  assert.doesNotThrow(() => extract.validateSpec(spec(declared), 'fixture'))
})

test('a client with an unknown language, a dir outside ~/ or an extra key is refused, naming the spec', () => {
  const bad = [
    { lang: 'cobol', dir: '~/app' },
    { lang: 'go', dir: '/tmp/app' },
    { lang: 'go', dir: 'app' },
    { lang: 'go', dir: '~' },
    { lang: 'go', dir: '~/' },
    { lang: 'go', dir: '~/../app' },
    { lang: 'go', dir: '~/a/../../app' },
    { lang: 'go', dir: '~/app', extra: true },
    { lang: 'go' },
    { dir: '~/app' },
    'go',
    null,
    []
  ]
  for (const client of bad) {
    assert.throws(() => extract.validateSpec(spec(client), 'fixture'), /spec fixture: client/, JSON.stringify(client))
  }
})

test('a client is only possible where the blocks run on the machine that runs the guide', () => {
  const systemd = { ...spec({ lang: 'go', dir: '~/app' }), env: 'systemd' }
  assert.throws(() => extract.validateSpec(systemd, 'fixture'), /spec fixture: client/)
})

test('every language a spec may name has a recipe, and the reverse', async () => {
  const { RECIPES } = await swapModule()
  assert.deepEqual(Object.keys(RECIPES).sort(), [...extract.CLIENT_LANGS].sort())
})

test('the two Go references declare their client project', async () => {
  const declared = Object.fromEntries(
    (await runner.loadSpecs()).filter(({ spec: s }) => s.client).map(({ name, spec: s }) => [name, s.client])
  )
  assert.deepEqual(declared['integration-go'], { lang: 'go', dir: '~/gaia-compose/go-service' })
  assert.deepEqual(declared['deployment-docker-compose'], { lang: 'go', dir: '~/gaia-compose/app' })
})

// --- reading build information ---

const published = `/out/go-service: go1.26.5
\tpath\texample.com/go-service
\tmod\texample.com/go-service\t(devel)\t
\tdep\t${MODULE}\t${PIN}\th1:f1ZFzEam11zsY+JPVBZOQ9lPFPdC+wKkenR1NkFA6Pc=
\tdep\tgolang.org/x/net\tv0.64.0\th1:53ifrhEzp+ONK30skBCpjs0ucZyn/eIpWUhqQQjrFNM=
\tbuild\t-compiler=gc
`

const local = `/out/go-service: go1.26.5
\tpath\texample.com/go-service
\tmod\texample.com/go-service\t(devel)\t
\tdep\t${MODULE}\t${PIN}
\t=>\t./.libs/go\t(devel)\t
\tdep\tgolang.org/x/net\tv0.64.0\th1:53ifrhEzp+ONK30skBCpjs0ucZyn/eIpWUhqQQjrFNM=
`

test('build information with a plain module line reads as published', async () => {
  const { goClientSource } = await swapModule()
  const read = goClientSource(published)
  assert.equal(read.source, 'published')
  assert.equal(read.version, PIN)
  assert.match(read.evidence, new RegExp(PIN))
})

test('build information with a replacement pointing into .libs reads as local', async () => {
  const { goClientSource } = await swapModule()
  const read = goClientSource(local)
  assert.equal(read.source, 'local')
  assert.match(read.evidence, /=> \.\/\.libs\/go/)
})

test('a replacement of another module says nothing about the client', async () => {
  const { goClientSource } = await swapModule()
  const other = published.replace(/(golang\.org\/x\/net\tv0\.64\.0).*\n/, '$1\n\t=>\t./.libs/net\t(devel)\t\n')
  assert.equal(goClientSource(other).source, 'published')
})

test('anything else is an error, not a guess', async () => {
  const { goClientSource } = await swapModule()
  const noClient = published.replace(MODULE, 'example.com/something-else')
  const elsewhere = local.replace('./.libs/go', '../libs/go')
  const otherModule = local.replace('./.libs/go\t(devel)', 'example.com/fork/go\tv1.0.0')
  const unsummed = published.replace(/\th1:f1ZF.*\n/, '\n')
  const twice = published + local
  for (const [name, text] of Object.entries({ empty: '', noClient, elsewhere, otherModule, unsummed, twice })) {
    assert.throws(() => goClientSource(text), /client/, name)
  }
})

test('the proof of a published run fails when given a swapped build, and the reverse', async () => {
  const { goClientSource, proofProblem } = await swapModule()
  const asPublished = goClientSource(published)
  const asLocal = goClientSource(local)
  assert.equal(proofProblem(asPublished, { local: false, pin: PIN }), null)
  assert.equal(proofProblem(asLocal, { local: true, pin: PIN }), null)
  assert.match(proofProblem(asLocal, { local: false, pin: PIN }), /published client.*libs/)
  assert.match(proofProblem(asPublished, { local: true, pin: PIN }), /libs.*published/)
  assert.match(proofProblem(asPublished, { local: false, pin: `${PIN}-rc.1` }), /pinned/)
})

// --- the pin ---

async function goModTree(versions) {
  const root = await mkdtemp(path.join(os.tmpdir(), 'gaia-pin-'))
  const files = ['examples/go-service/go.mod', 'deploy/docker/app/go.mod']
  for (const [i, file] of files.entries()) {
    await mkdir(path.join(root, path.dirname(file)), { recursive: true })
    const line = versions[i] === undefined ? '' : `require ${MODULE} ${versions[i]}\n`
    await writeFile(path.join(root, file), `module example.com/x\n\ngo 1.26.0\n\n${line}`)
  }
  return root
}

test('the pin is the one version both Go manifests require; a difference or a gap is an error', async () => {
  const { RECIPES } = await swapModule()
  assert.match(await RECIPES.go.pin(REPO_ROOT), /^v\d/)
  const same = await goModTree([PIN, PIN])
  const differs = await goModTree([PIN, `${PIN}-rc.1`])
  const gap = await goModTree([PIN, undefined])
  try {
    assert.equal(await RECIPES.go.pin(same), PIN)
    await assert.rejects(RECIPES.go.pin(differs), /differ/)
    await assert.rejects(RECIPES.go.pin(gap), /deploy\/docker\/app\/go\.mod/)
  } finally {
    for (const dir of [same, differs, gap]) await rm(dir, { recursive: true, force: true })
  }
})

// --- completeness, the swap and the proof, with the tools replaced ---

test('a Go project is complete only with manifest, source and Dockerfile', async () => {
  const { RECIPES, isComplete } = await swapModule()
  const dir = await mkdtemp(path.join(os.tmpdir(), 'gaia-complete-'))
  try {
    for (const file of ['go.mod', 'main.go']) {
      assert.equal(await isComplete(dir, RECIPES.go), false, `before ${file}`)
      await writeFile(path.join(dir, file), 'x\n')
    }
    assert.equal(await isComplete(dir, RECIPES.go), false, 'without a Dockerfile')
    await writeFile(path.join(dir, 'Dockerfile'), 'x\n')
    assert.equal(await isComplete(dir, RECIPES.go), true)
    assert.equal(await isComplete(path.join(dir, 'absent'), RECIPES.go), false)
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})

test('the Go swap copies libs/go into the project and replaces the module with GOWORK off', async () => {
  const { RECIPES } = await swapModule()
  const dir = await mkdtemp(path.join(os.tmpdir(), 'gaia-swap-'))
  const calls = []
  const run = async (command, args, options) => {
    calls.push({ command, args, cwd: options.cwd, gowork: options.env.GOWORK, home: options.env.HOME })
    return { code: 0, output: '' }
  }
  try {
    await RECIPES.go.swap(dir, REPO_ROOT, { run })
    const copied = await readFile(path.join(dir, '.libs', 'go', 'client', 'client.go'), 'utf8')
    assert.equal(copied, await readFile(path.join(REPO_ROOT, 'libs', 'go', 'client', 'client.go'), 'utf8'))
    assert.ok(existsSync(path.join(dir, '.libs', 'go', 'go.mod')))
    assert.deepEqual(
      calls.map((c) => [c.command, ...c.args]),
      [
        ['go', 'mod', 'edit', `-replace=${MODULE}=./.libs/go`],
        ['go', 'mod', 'tidy']
      ]
    )
    for (const call of calls) {
      assert.equal(call.cwd, dir)
      assert.equal(call.gowork, 'off')
      assert.equal(call.home, process.env.HOME, 'the module cache stays out of the sandbox')
    }
    const failing = async () => ({ code: 1, output: 'go: something broke\n' })
    await assert.rejects(RECIPES.go.swap(dir, REPO_ROOT, { run: failing }), /go mod edit.*something broke/)
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})

test('the Go proof builds the build stage, reads the binary in it and removes only its own tag', async () => {
  const { RECIPES } = await swapModule()
  const calls = []
  const answering = (failAt) => async (command, args, options) => {
    calls.push([command, ...args, options.cwd])
    return args[0] === failAt ? { code: 1, output: 'boom\n' } : { code: 0, output: args[0] === 'run' ? local : '' }
  }
  const read = await RECIPES.go.proof('/p', 'gaia-guide-proof-x-1', { run: answering(undefined) })
  assert.equal(read.source, 'local')
  assert.deepEqual(calls, [
    ['docker', 'build', '--load', '--target', 'build', '-t', 'gaia-guide-proof-x-1', '.', '/p'],
    ['docker', 'run', '--rm', '--network', 'none', 'gaia-guide-proof-x-1', 'go', 'version', '-m', '/out', '/p'],
    ['docker', 'rmi', 'gaia-guide-proof-x-1', '/p']
  ])
  calls.length = 0
  await assert.rejects(RECIPES.go.proof('/p', 't', { run: answering('run') }), /boom/)
  assert.deepEqual(calls.at(-1).slice(0, 3), ['docker', 'rmi', 't'], 'the tag is removed when reading it fails')
  calls.length = 0
  await assert.rejects(RECIPES.go.proof('/p', 't', { run: answering('build') }), /boom/)
  assert.equal(calls.length, 1, 'nothing to remove when nothing was built')
})

// --- the Rust recipe ---

// Copied from real `cargo tree --locked --offline -i gaia-client` runs in the
// build stage of examples/rust-actix, standard output and error together.
const CRATE_PUBLISHED = 'gaia-client v0.0.2\n└── rust-actix v0.1.0 (/src)\n'
const CRATE_LOCAL = 'gaia-client v0.0.2 (/src/.libs/gaia-client)\n└── rust-actix v0.1.0 (/src)\n'
// The same build with a patch whose version did not match: a warning and exit 0.
const CRATE_IGNORED_PATCH = [
  'warning: patch `gaia-client v0.1.0 (/src/.libs/gaia-client)` was not used in the crate graph',
  'help: Check that the patched package version and available features are compatible',
  '      with the dependency requirements. If the patch has a different version from',
  '      what is locked in the Cargo.lock file, run `cargo update` to use the new',
  '      version. This may also occur with an optional dependency that is not enabled.',
  CRATE_PUBLISHED
].join('\n')

test('the dependency tree tells the published crate from the copy of libs/rust', async () => {
  const { rustClientSource } = await swapModule()
  assert.deepEqual(rustClientSource(CRATE_PUBLISHED), {
    source: 'published',
    version: '0.0.2',
    evidence: 'gaia-client v0.0.2'
  })
  assert.deepEqual(rustClientSource(CRATE_LOCAL), {
    source: 'local',
    version: '0.0.2',
    evidence: 'gaia-client v0.0.2 (/src/.libs/gaia-client)'
  })
  assert.throws(() => rustClientSource('error: package ID specification did not match\n'), /found 0/)
  assert.throws(() => rustClientSource(`${CRATE_PUBLISHED}${CRATE_LOCAL}`), /found 2/)
  assert.throws(
    () => rustClientSource('gaia-client v0.0.2 (https://example.com/gaia.git#abc)\n'),
    /comes from "https:\/\/example\.com/
  )
})

test('an ignored Cargo patch reads as the published crate, so a swapped run fails', async () => {
  const { rustClientSource, proofProblem } = await swapModule()
  const proof = rustClientSource(CRATE_IGNORED_PATCH)
  assert.equal(proof.source, 'published')
  assert.match(proofProblem(proof, { local: true, pin: '0.0.2' }), /built with the published client 0\.0\.2/)
})

test('the Rust pin is the exact version the example requires; a looser one is an error', async () => {
  const { RECIPES, cargoPin } = await swapModule()
  assert.match(await RECIPES.rust.pin(REPO_ROOT), /^\d+\.\d+\.\d+$/)
  assert.equal(cargoPin('gaia-client = "=1.2.3"\n', 'Cargo.toml'), '1.2.3')
  assert.equal(cargoPin('gaia-client = { version = "=1.2.3-rc.1" }\n', 'Cargo.toml'), '1.2.3-rc.1')
  for (const bad of ['"1.2.3"', '"^1.2.3"', '"=1.2"', '{ path = "x" }']) {
    assert.throws(() => cargoPin(`gaia-client = ${bad}\n`, 'Cargo.toml'), /Cargo\.toml/, bad)
  }
  assert.throws(() => cargoPin('[dependencies]\n', 'Cargo.toml'), /does not require gaia-client/)
})

test('only the version of the [package] table is rewritten, and there must be one', async () => {
  const { withPackageVersion } = await swapModule()
  const manifest = '[package]\nname = "a"\nversion = "0.1.0"\n\n[dependencies.tonic]\nversion = "0.11"\n'
  assert.equal(withPackageVersion(manifest, '0.0.2'), manifest.replace('0.1.0', '0.0.2'))
  assert.throws(() => withPackageVersion('[package]\nversion.workspace = true\n', '0.0.2'), /found 0/)
  assert.throws(() => withPackageVersion('[dependencies]\nversion = "1"\n', '0.0.2'), /found 0/)
})

test('the Rust swap copies libs/rust, gives it the pinned version, patches and updates the lock', async () => {
  const { RECIPES } = await swapModule()
  const dir = await mkdtemp(path.join(os.tmpdir(), 'gaia-swap-'))
  const calls = []
  const run = async (command, args, options) => {
    calls.push([command, ...args, options.cwd])
    return { code: 0, output: '' }
  }
  const project = '[package]\nname = "x"\nversion = "0.1.0"\n\n[dependencies]\ngaia-client = "=9.8.7"\n'
  try {
    await writeFile(path.join(dir, 'Cargo.toml'), project)
    await RECIPES.rust.swap(dir, REPO_ROOT, { run })
    const copy = path.join(dir, '.libs', 'gaia-client')
    const source = await readFile(path.join(REPO_ROOT, 'libs', 'rust', 'src', 'client.rs'), 'utf8')
    assert.equal(await readFile(path.join(copy, 'src', 'client.rs'), 'utf8'), source)
    assert.match(await readFile(path.join(copy, 'Cargo.toml'), 'utf8'), /^\[package\]\nname = "gaia-client"\nversion = "9\.8\.7"$/m)
    assert.equal(
      await readFile(path.join(dir, 'Cargo.toml'), 'utf8'),
      `${project}\n[patch.crates-io]\ngaia-client = { path = ".libs/gaia-client" }\n`
    )
    assert.deepEqual(calls, [['cargo', 'update', '-p', 'gaia-client', dir]])
    await writeFile(path.join(dir, 'Cargo.toml'), project)
    const failing = async () => ({ code: 101, output: 'error: no matching package\n' })
    await assert.rejects(RECIPES.rust.swap(dir, REPO_ROOT, { run: failing }), /cargo update.*no matching package/)
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})

test('the Rust proof asks Cargo in the build stage, offline, and removes only its own tag', async () => {
  const { RECIPES } = await swapModule()
  const calls = []
  const answering = (failAt) => async (command, args, options) => {
    calls.push([command, ...args, options.cwd])
    return args[0] === failAt ? { code: 1, output: 'boom\n' } : { code: 0, output: args[0] === 'run' ? CRATE_LOCAL : '' }
  }
  const read = await RECIPES.rust.proof('/p', 'gaia-guide-proof-x-1', { run: answering(undefined) })
  assert.equal(read.source, 'local')
  assert.deepEqual(calls, [
    ['docker', 'build', '--load', '--target', 'build', '-t', 'gaia-guide-proof-x-1', '.', '/p'],
    ['docker', 'run', '--rm', '--network', 'none', 'gaia-guide-proof-x-1', 'cargo', 'tree', '--locked', '--offline', '-i', 'gaia-client', '/p'],
    ['docker', 'rmi', 'gaia-guide-proof-x-1', '/p']
  ])
  calls.length = 0
  await assert.rejects(RECIPES.rust.proof('/p', 't', { run: answering('run') }), /boom/)
  assert.deepEqual(calls.at(-1).slice(0, 3), ['docker', 'rmi', 't'], 'the tag is removed when reading it fails')
})

// --- the runner ---

const block = (...commands) => ['```sh', 'cd ~', '# Requires: none', ...commands, '```', ''].join('\n')
const done = ['```text', 'done', '```', ''].join('\n')

const WRITE_MANIFEST = 'mkdir -p app && printf m > app/go.mod && printf s > app/main.go'
const WRITE_DOCKERFILE = 'printf d > app/Dockerfile'

async function fixtureGuide(page, { client } = {}) {
  const dir = await mkdtemp(path.join(os.tmpdir(), 'gaia-client-'))
  const pagePath = path.join(dir, 'page.md')
  await writeFile(pagePath, page)
  const clientYaml = client ? `client: { lang: ${client.lang}, dir: ${client.dir} }\n` : ''
  await writeFile(
    path.join(dir, 'fixture.yaml'),
    `source: ${pagePath}\nenv: dir\nafter: []\nteardown: ""\ntimeout_seconds: 60\n${clientYaml}`
  )
  return dir
}

/** A recipe that records what the runner asked of it and reports `source`. */
function fakeClients(events, source) {
  return {
    go: {
      files: ['go.mod', 'main.go', 'Dockerfile'],
      pin: async () => PIN,
      swap: async (dir) => {
        events.push(`swap ${path.basename(dir)}`)
        await writeFile(path.join(dir, 'swapped'), 'x')
        return 'swapped to libs/go'
      },
      proof: async (dir, tag) => {
        events.push(`proof ${path.basename(dir)}`)
        assert.match(tag, /^gaia-guide-proof-fixture-[0-9a-f]{8}$/)
        const actual = source ?? (existsSync(path.join(dir, 'swapped')) ? 'local' : 'published')
        return { source: actual, version: PIN, evidence: `dep ${MODULE} ${PIN} (${actual})` }
      }
    }
  }
}

const CLIENT = { lang: 'go', dir: '~/app' }

test('the runner swaps once, when the project is complete, before the next block, and proves it at the end', async () => {
  const page =
    block(WRITE_MANIFEST) +
    block('test ! -e app/swapped', WRITE_DOCKERFILE) +
    block('test -e app/swapped') +
    block('echo done') +
    done
  const dir = await fixtureGuide(page, { client: CLIENT })
  try {
    const events = []
    const lines = []
    const result = await runner.runGuide('fixture', {
      guidesDir: dir,
      localLibs: true,
      clients: fakeClients(events),
      log: (line) => lines.push(line)
    })
    assert.deepEqual(result, { ok: true, reason: '' })
    assert.deepEqual(events, ['swap app', 'proof app'])
    assert.ok(lines.some((l) => l.includes('swapped to libs/go')), 'the swap is logged')
    assert.ok(lines.some((l) => l.includes(`dep ${MODULE} ${PIN} (local)`)), 'the proof line is logged')
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})

test('a run as committed swaps nothing and is still proven', async () => {
  const page = block(WRITE_MANIFEST, WRITE_DOCKERFILE) + block('test ! -e app/swapped', 'echo done') + done
  const dir = await fixtureGuide(page, { client: CLIENT })
  const anyTree = await fixtureGuide(block(WRITE_MANIFEST, WRITE_DOCKERFILE) + block('echo done') + done, { client: CLIENT })
  try {
    const events = []
    const base = { guidesDir: dir, log: () => {} }
    assert.deepEqual(await runner.runGuide('fixture', { ...base, clients: fakeClients(events) }), { ok: true, reason: '' })
    assert.deepEqual(events, ['proof app'])
    const wrong = await runner.runGuide('fixture', { ...base, clients: fakeClients([], 'local') })
    assert.equal(wrong.ok, false)
    assert.match(wrong.reason, /published client.*libs/)
    const silent = await runner.runGuide('fixture', { ...base, guidesDir: anyTree, localLibs: true, clients: fakeClients([], 'published') })
    assert.equal(silent.ok, false, 'a swap that silently does nothing fails the run')
    assert.match(silent.reason, /libs.*published/)
  } finally {
    await rm(dir, { recursive: true, force: true })
    await rm(anyTree, { recursive: true, force: true })
  }
})

test('a client project that never becomes complete fails, naming the directory', async () => {
  const dir = await fixtureGuide(block(WRITE_MANIFEST) + block('echo done') + done, { client: CLIENT })
  try {
    for (const localLibs of [false, true]) {
      const events = []
      const result = await runner.runGuide('fixture', { guidesDir: dir, localLibs, clients: fakeClients(events), log: () => {} })
      assert.equal(result.ok, false)
      assert.match(result.reason, /~\/app never became complete/)
      assert.deepEqual(events, [])
    }
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})

test('a project completed only by the last block fails under --local-libs: nothing built the swapped client', async () => {
  const page = block(WRITE_MANIFEST, WRITE_DOCKERFILE, 'echo done') + done
  const dir = await fixtureGuide(page, { client: CLIENT })
  try {
    const events = []
    const result = await runner.runGuide('fixture', { guidesDir: dir, localLibs: true, clients: fakeClients(events), log: () => {} })
    assert.equal(result.ok, false)
    assert.match(result.reason, /~\/app.*not swapped/)
    assert.deepEqual(events, [])
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})

test('--local-libs with a spec that has no client key is a usage error', async () => {
  const dir = await fixtureGuide(block('echo done') + done)
  try {
    const run = spawnSync(process.execPath, [RUN_GUIDE, 'fixture', '--specs-dir', dir, '--local-libs'], { encoding: 'utf8' })
    assert.equal(run.status, 2, run.stdout + run.stderr)
    assert.match(run.stderr, /--local-libs.*fixture.*client/)
    assert.match(run.stderr, /usage:/)
    assert.doesNotMatch(run.stdout, /block 1\//, 'nothing ran')
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})

test('a failing block is reported with its spec and its combined output', async () => {
  const dir = await fixtureGuide(block('echo to-stdout', 'echo to-stderr >&2', 'exit 3') + block('echo done') + done)
  try {
    const result = await runner.runGuide('fixture', { guidesDir: dir, log: () => {} })
    assert.equal(result.ok, false)
    assert.equal(result.spec, 'fixture')
    assert.match(result.output, /to-stdout/)
    assert.match(result.output, /to-stderr/)
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})
