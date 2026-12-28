// Block rules, spec schema and the three DOCS-02 edges of the guide runner
// (D-10, DOCS-02): ordering, empty and adjacency. The pure helpers of
// scripts/lib/extract-commands.mjs are tested on good and bad input first; the
// adjacency edge spawns the real runner on a fixture page.
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import { exampleFiles } from '../scripts/lib/example-files.mjs'
import * as lib from '../scripts/lib/extract-commands.mjs'
import * as runner from '../scripts/run-guide.mjs'

const { parseDownload, parseRequires, runnableBlocks, validateBlock, validateSpec } = lib

const RUN_GUIDE = fileURLToPath(new URL('../scripts/run-guide.mjs', import.meta.url))
const REPO_ROOT = fileURLToPath(new URL('../../..', import.meta.url))

const fence = (lang, body) => '```' + lang + '\n' + body + '\n```\n'
const block = (...lines) => fence('sh', ['cd ~', '# Requires: none', ...lines].join('\n'))

// ordering edge

test('runnableBlocks returns sh blocks in source order, including one nested in a list item', () => {
  const md = [
    '# Page',
    '',
    fence('sh', 'echo one'),
    '1. A step:',
    '',
    '   ' + fence('sh', 'echo two').trimEnd().split('\n').join('\n   '),
    '',
    fence('sh', 'echo three')
  ].join('\n')
  const blocks = runnableBlocks(md, 'page.md')
  assert.deepEqual(
    blocks.map((b) => b.code),
    ['echo one', 'echo two', 'echo three']
  )
  const lines = blocks.map((b) => b.line)
  assert.deepEqual(lines, [...lines].sort((a, b) => a - b))
  assert.ok(blocks.every((b) => b.file === 'page.md'))
})

test('runnableBlocks ignores code blocks in other languages', () => {
  const md = [fence('js', 'console.log(1)'), fence('sh', 'echo kept'), fence('bash', 'echo no')].join('\n')
  assert.deepEqual(
    runnableBlocks(md, 'p.md').map((b) => b.code),
    ['echo kept']
  )
})

test('runnableBlocks binds a directly following text block as expected', () => {
  const md = [fence('sh', 'echo hi'), fence('text', 'hi')].join('')
  const [only] = runnableBlocks(md, 'p.md')
  assert.equal(only.expected, 'hi')
})

test('a text block separated from its sh block by a paragraph is not bound', () => {
  const md = [fence('sh', 'echo hi'), 'Some prose in between.\n', fence('text', 'hi')].join('\n')
  const [only] = runnableBlocks(md, 'p.md')
  assert.equal(only.expected, undefined)
})

test('an .mdx source is rejected, naming the file', () => {
  assert.throws(() => runnableBlocks(fence('sh', 'echo hi'), 'content/page.mdx'), /content\/page\.mdx/)
})

// empty edge

test('chainProblems: a source with no sh block yields an error naming the file', () => {
  const problems = lib.chainProblems([], 'content/empty.md')
  assert.equal(problems.length, 1)
  assert.match(problems[0], /content\/empty\.md/)
})

test('chainProblems: a last block without expected output yields an error naming the file', () => {
  const blocks = runnableBlocks(block('echo hi'), 'content/open.md')
  const problems = lib.chainProblems(blocks, 'content/open.md')
  assert.equal(problems.length, 1)
  assert.match(problems[0], /content\/open\.md/)
})

test('chainProblems: a last block whose expected output is blank yields an error', () => {
  const blocks = runnableBlocks(block('echo hi') + fence('text', '   '), 'content/blank.md')
  assert.equal(lib.chainProblems(blocks, 'content/blank.md').length, 1)
})

test('chainProblems: a valid chain yields no problems', () => {
  const md = block('echo one') + block('echo two') + fence('text', 'two')
  assert.deepEqual(lib.chainProblems(runnableBlocks(md, 'ok.md'), 'ok.md'), [])
})

// block rules

test('validateBlock accepts a block with the cd and Requires lines', () => {
  assert.deepEqual(validateBlock({ file: 'p.md', line: 3, code: 'cd ~\n# Requires: none\necho hi' }), [])
})

test('validateBlock reports a missing cd first line as file:line', () => {
  const errors = validateBlock({ file: 'p.md', line: 7, code: '# Requires: none\necho hi' })
  assert.ok(errors.some((e) => e.startsWith('p.md:7:') && /cd/.test(e)))
})

test('validateBlock reports a missing Requires second line as file:line', () => {
  const errors = validateBlock({ file: 'p.md', line: 9, code: 'cd ~\necho hi' })
  assert.ok(errors.some((e) => e.startsWith('p.md:9:') && /Requires/.test(e)))
})

test('validateBlock reports a download marker with an unknown key as file:line', () => {
  const errors = validateBlock({ file: 'p.md', line: 4, code: 'cd ~\n# Requires: none\n# step: download bogus=./x\ntrue' })
  assert.ok(errors.some((e) => e.startsWith('p.md:4:') && /bogus/.test(e)))
})

test('validateBlock reports a contradictory Requires line as file:line', () => {
  const errors = validateBlock({ file: 'p.md', line: 12, code: 'cd ~\n# Requires: none, curl\necho hi' })
  assert.ok(errors.some((e) => e.startsWith('p.md:12:') && /none/.test(e)))
})

test('parseDownload accepts the gaia-linux key and still rejects other unknown keys', () => {
  assert.deepEqual(parseDownload('# step: download gaia-linux=./gaia-linux'), { 'gaia-linux': './gaia-linux' })
  assert.deepEqual(parseDownload('# step: download gaia=./gaia gaia-linux=./gaia-linux'), {
    gaia: './gaia',
    'gaia-linux': './gaia-linux'
  })
  assert.throws(() => parseDownload('# step: download gaia-darwin=./x'), /gaia-darwin/)
})

// the test-only download key of the browser leak scan (D-16)

const LEAK_STEP = 'cd ~\n# Requires: none\n# step: download nextjs-leak=./nextjs-leak\nexit 1'

test('parseDownload accepts the nextjs-leak key', () => {
  assert.deepEqual(parseDownload('# step: download nextjs-leak=./nextjs-leak'), { 'nextjs-leak': './nextjs-leak' })
  assert.deepEqual(lib.TEST_ONLY_KEYS, ['nextjs-leak'])
})

test('a published page or a skill cannot ask for the leaking files', () => {
  const published = [
    'content/integrations/nextjs.md',
    'content/skills/consuming-gaia-secrets.md',
    '../../.claude/skills/consuming-gaia-secrets/SKILL.md',
    '../../.claude/skills/consuming-gaia-secrets-nextjs/references/notes.md',
    '../../somewhere/SKILL.md'
  ]
  for (const file of published) {
    const errors = validateBlock({ file, line: 5, code: LEAK_STEP })
    assert.ok(errors.some((e) => e.startsWith(`${file}:5:`) && /nextjs-leak download key is for tests/.test(e)), file)
  }
  assert.deepEqual(validateBlock({ file: 'test/guides/nextjs-leak-scan.md', line: 5, code: LEAK_STEP }), [])
})

test('a skill page with the test-only key fails before any block runs; another page gets the files', async () => {
  const page =
    block('echo "ran the first block"') +
    '\n' +
    block('# step: download nextjs-leak=./leak', 'exit 1') +
    '\n' +
    block('test -f leak/scan-browser-leak.mjs', 'test -f leak/app/page.tsx', 'test -f leak/app/leak-client.tsx', 'echo placed') +
    fence('text', 'placed')
  const dir = await fixtureGuide('gaia-leakkey-', page)
  try {
    const lines = []
    const options = { guidesDir: dir, log: (l) => lines.push(l) }
    assert.deepEqual(await runner.runGuide('fixture', options), { ok: true, reason: '' })
    // The same page as a skill: refused while the pages are read.
    const skill = path.join(dir, 'SKILL.md')
    await writeFile(skill, page)
    await writeFile(path.join(dir, 'refused.yaml'), `source: ${skill}\nenv: dir\nafter: []\nteardown: ""\ntimeout_seconds: 60\n`)
    lines.length = 0
    const refused = await runner.runGuide('refused', options)
    assert.equal(refused.ok, false)
    assert.match(refused.reason, /nextjs-leak download key is for tests/)
    assert.deepEqual(lines, [], 'no block ran and nothing was placed')
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})

test('the leak scan runs after the whole Next.js guide, from a page that is not published', async () => {
  const specs = await runner.loadSpecs()
  const leak = specs.find((s) => s.name === 'integration-nextjs-leak')
  assert.deepEqual(leak.spec.after, ['integration-nextjs'])
  assert.equal(leak.spec.client, undefined)
  assert.ok(leak.spec.timeout_seconds <= 1700)
  assert.ok(leak.sourcePath.endsWith(path.join('test', 'guides', 'nextjs-leak-scan.md')))
  const users = []
  for (const s of specs) {
    const text = await readFile(s.sourcePath, 'utf8')
    if (/# step: download .*nextjs-leak=/.test(text)) users.push(s.name)
  }
  assert.deepEqual(users, ['integration-nextjs-leak'])
  // The leaking code is kept out of everything a reader is told to copy.
  const examples = spawnSync('git', ['grep', '-l', 'leak-client', '--', 'examples'], { cwd: REPO_ROOT, encoding: 'utf8' })
  assert.equal(examples.status, 1, examples.stdout + examples.stderr)
})

test('parseRequires splits paths from commands', () => {
  assert.deepEqual(parseRequires('# Requires: ./gaia, passphrase.txt, curl, docker'), {
    none: false,
    paths: ['./gaia', 'passphrase.txt'],
    commands: ['curl', 'docker']
  })
})

test('parseRequires: none alone means nothing is required', () => {
  assert.deepEqual(parseRequires('# Requires: none'), { none: true, paths: [], commands: [] })
})

test('parseRequires: none mixed with another item is an error', () => {
  // `none, curl` is contradictory; reading it as "nothing required" would skip curl.
  assert.throws(() => parseRequires('# Requires: none, curl'), /none/)
})

test('parseDownload parses key=path pairs and rejects unknown keys', () => {
  assert.deepEqual(parseDownload('# step: download gaia=./gaia'), { gaia: './gaia' })
  assert.throws(() => parseDownload('# step: download bogus=./x'), /bogus/)
  assert.throws(() => parseDownload('# step: download gaia'), /no path/)
})

test('parseDownload accepts an example/<name> key and rejects a bad name or an empty path', () => {
  assert.deepEqual(parseDownload('# step: download example/go-service=./go-service'), {
    'example/go-service': './go-service'
  })
  assert.throws(() => parseDownload('# step: download example/Go_Service=./x'), /unknown download key/)
  assert.throws(() => parseDownload('# step: download example/../deploy=./x'), /unknown download key/)
  assert.throws(() => parseDownload('# step: download example/=./x'), /unknown download key/)
  assert.throws(() => parseDownload('# step: download example/go-service='), /no path/)
})

test('exampleFiles lists what a clone would hold, and rejects an unknown or malformed name', async () => {
  const root = await mkdtemp(path.join(os.tmpdir(), 'gaia-example-'))
  try {
    const dir = path.join(root, 'examples', 'demo')
    await mkdir(path.join(dir, 'lib'), { recursive: true })
    await mkdir(path.join(dir, 'node_modules'), { recursive: true })
    await writeFile(path.join(dir, '.gitignore'), 'node_modules/\n/demo\n')
    await writeFile(path.join(dir, 'compose.gaia.yaml'), 'services: {}\n')
    await writeFile(path.join(dir, 'lib', 'tracked.txt'), 'x\n')
    await writeFile(path.join(dir, 'gone.txt'), 'x\n')
    const git = (...args) => assert.equal(spawnSync('git', args, { cwd: root }).status, 0, `git ${args.join(' ')}`)
    git('init', '-q')
    git('add', 'examples')
    await rm(path.join(dir, 'gone.txt'))
    await writeFile(path.join(dir, 'new.txt'), 'not committed yet\n')
    await writeFile(path.join(dir, 'demo'), 'a build output\n')
    await writeFile(path.join(dir, 'node_modules', 'dep.js'), '\n')

    assert.deepEqual(exampleFiles('demo', root), ['.gitignore', 'compose.gaia.yaml', 'lib/tracked.txt', 'new.txt'])
    assert.throws(() => exampleFiles('nothing', root), /no such reference integration/)
    assert.throws(() => exampleFiles('../examples/demo', root), /must match/)
  } finally {
    await rm(root, { recursive: true, force: true })
  }
})

// spec schema

const goodSpec = () => ({ source: 'content/x.md', env: 'dir', after: [], teardown: '', timeout_seconds: 60 })

test('validateSpec accepts a complete spec', () => {
  const spec = goodSpec()
  assert.equal(validateSpec(spec, 'x'), spec)
})

test('validateSpec rejects an unknown key', () => {
  assert.throws(() => validateSpec({ ...goodSpec(), colour: 'red' }, 'x'), /colour/)
})

test('validateSpec rejects an env other than dir or systemd', () => {
  assert.throws(() => validateSpec({ ...goodSpec(), env: 'host' }, 'x'), /env/)
  assert.throws(() => validateSpec({ ...goodSpec(), env: 'privileged' }, 'x'), /dir, systemd/)
})

test('validateSpec accepts env: systemd (D-18)', () => {
  const spec = { ...goodSpec(), env: 'systemd', teardown: 'sudo systemctl stop gaia || true' }
  assert.equal(validateSpec(spec, 'x'), spec)
  assert.deepEqual(lib.ENV_VALUES, ['dir', 'systemd'])
})

test('validateSpec rejects a non-array after', () => {
  assert.throws(() => validateSpec({ ...goodSpec(), after: 'quickstart' }, 'x'), /after/)
})

test('validateSpec rejects a spec name with uppercase', () => {
  assert.throws(() => validateSpec(goodSpec(), 'Quickstart'), /\^\[a-z0-9-\]\+\$/)
})

test('validateSpec accepts assets: a map from a sandbox target to a repository file', () => {
  const spec = { ...goodSpec(), assets: { '~/gaia-hero/docker-compose.yml': 'deploy/docker/docker-compose.yml', '/etc/x': 'a/b' } }
  assert.equal(validateSpec(spec, 'x'), spec)
})

test('validateSpec rejects assets of any other shape', () => {
  const bad = [
    ['an array', ['deploy/x']],
    ['null', null],
    ['a relative target key', { 'gaia/x.yml': 'deploy/x.yml' }],
    ['a non-string value', { '~/x': 4 }],
    ['an empty value', { '~/x': '' }],
    ['an absolute repository path', { '~/x': '/etc/passwd' }],
    ['a repository path with ..', { '~/x': 'deploy/../secret' }]
  ]
  for (const [what, assets] of bad) {
    assert.throws(() => validateSpec({ ...goodSpec(), assets }, 'x'), /assets/, what)
  }
})

// runner capabilities: Linux binary, per-run Compose project

test('resolveLinuxBinary: the explicit Linux binary, else --binary on Linux, else nothing', () => {
  assert.equal(runner.resolveLinuxBinary({ platform: 'darwin', binary: '/b/gaia', linuxBinary: '/b/gaia-linux' }), '/b/gaia-linux')
  assert.equal(runner.resolveLinuxBinary({ platform: 'linux', binary: '/b/gaia', linuxBinary: '/b/gaia-linux' }), '/b/gaia-linux')
  assert.equal(runner.resolveLinuxBinary({ platform: 'linux', binary: '/b/gaia' }), '/b/gaia')
  assert.equal(runner.resolveLinuxBinary({ platform: 'darwin', binary: '/b/gaia' }), undefined)
  assert.equal(runner.resolveLinuxBinary({ platform: 'linux' }), undefined)
})

test('guideEnv sets HOME, COMPOSE_PROJECT_NAME and DOCKER_CONFIG only when unset', () => {
  const opts = { sandbox: '/tmp/sb', spec: 'compose', realHome: '/home/dev', suffix: 'ab12cd34' }
  const env = runner.guideEnv({ PATH: '/bin', HOME: '/home/dev', COMPOSE_PROJECT_NAME: 'gaia-hero' }, opts)
  assert.equal(env.HOME, '/tmp/sb')
  assert.equal(env.PATH, '/bin')
  assert.equal(env.COMPOSE_PROJECT_NAME, 'gaia-guide-compose-ab12cd34', 'a developer project name is overridden')
  assert.equal(env.DOCKER_CONFIG, '/home/dev/.docker')
  const kept = runner.guideEnv({ DOCKER_CONFIG: '/custom' }, opts)
  assert.equal(kept.DOCKER_CONFIG, '/custom')
})

async function fixtureGuide(prefix, page) {
  const dir = await mkdtemp(path.join(os.tmpdir(), prefix))
  const pagePath = path.join(dir, 'page.md')
  await writeFile(pagePath, page)
  await writeFile(path.join(dir, 'fixture.yaml'), `source: ${pagePath}\nenv: dir\nafter: []\nteardown: ""\ntimeout_seconds: 60\n`)
  return dir
}

test('a gaia-linux download key copies the Linux binary; without one the run fails naming --linux-binary', async () => {
  const page =
    block('# step: download gaia-linux=./gaia-linux') +
    '\n' +
    block('test -x ./gaia-linux', 'echo present') +
    fence('text', 'present')
  const dir = await fixtureGuide('gaia-linuxkey-', page)
  try {
    const base = { guidesDir: dir, platform: 'darwin', binary: process.execPath, log: () => {} }
    const missing = await runner.runGuide('fixture', base)
    assert.equal(missing.ok, false)
    assert.match(missing.reason, /--linux-binary/)
    const found = await runner.runGuide('fixture', { ...base, linuxBinary: process.execPath })
    assert.deepEqual(found, { ok: true, reason: '' })
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})

test('every guide run sees its own COMPOSE_PROJECT_NAME, never the developer one', async () => {
  const page = block('echo "project=$COMPOSE_PROJECT_NAME"') + fence('text', 'project=gaia-guide-fixture-')
  const dir = await fixtureGuide('gaia-composename-', page)
  const saved = process.env.COMPOSE_PROJECT_NAME
  process.env.COMPOSE_PROJECT_NAME = 'gaia-hero'
  try {
    const result = await runner.runGuide('fixture', { guidesDir: dir, binary: process.execPath, log: () => {} })
    assert.deepEqual(result, { ok: true, reason: '' })
  } finally {
    if (saved === undefined) delete process.env.COMPOSE_PROJECT_NAME
    else process.env.COMPOSE_PROJECT_NAME = saved
    await rm(dir, { recursive: true, force: true })
  }
})

// adjacency edge: the real runner, a fixture page, no shared shell state

test('adjacency: a variable exported in one block is unset in the next', async () => {
  const dir = await mkdtemp(path.join(os.tmpdir(), 'gaia-adjacency-'))
  try {
    const page = path.join(dir, 'page.md')
    await writeFile(page, block('export LEAK=1') + '\n' + block('echo "${LEAK:-unset}"') + fence('text', 'unset'))
    await writeFile(
      path.join(dir, 'adjacency-fixture.yaml'),
      `source: ${page}\nenv: dir\nafter: []\nteardown: ""\ntimeout_seconds: 60\n`
    )
    const env = { ...process.env }
    delete env.LEAK
    const run = spawnSync(
      process.execPath,
      [RUN_GUIDE, 'adjacency-fixture', '--specs-dir', dir, '--binary', process.execPath],
      { env, encoding: 'utf8' }
    )
    const lines = run.stdout.trim().split('\n')
    assert.equal(lines[lines.length - 1], 'PASS adjacency-fixture', run.stdout + run.stderr)
    assert.equal(run.status, 0)
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})

// heredoc forms: the tee form writes a file the reader's own account cannot (Plan 11)

test('heredocPayloads reads the sudo tee and tee forms next to cat', () => {
  const [b] = runnableBlocks(
    block(
      "sudo tee /etc/systemd/system/gaia.service > /dev/null <<'EOF'",
      '[Unit]',
      'Description=x',
      'EOF',
      "tee out.txt <<'END'",
      'plain',
      'END',
      "sudo -u gaia tee /var/lib/gaia/seed.json >/dev/null <<'EOF'",
      '{"a":1}',
      'EOF',
      "sudo tee '/etc/gaia/quoted name.json' <<'EOF'",
      'q',
      'EOF',
      "cat > c.txt <<'EOF'",
      'cat form',
      'EOF'
    ),
    'fixture.md'
  )
  assert.deepEqual(lib.heredocPayloads(b), [
    { target: '/etc/systemd/system/gaia.service', payload: '[Unit]\nDescription=x\n' },
    { target: '~/out.txt', payload: 'plain\n' },
    { target: '/var/lib/gaia/seed.json', payload: '{"a":1}\n' },
    { target: '/etc/gaia/quoted name.json', payload: 'q\n' },
    { target: '~/c.txt', payload: 'cat form\n' }
  ])
})

test('heredocPayloads ignores a tee that is not a quoted-delimiter heredoc', () => {
  const [b] = runnableBlocks(
    block('echo hi | sudo tee /etc/x > /dev/null', 'sudo tee /etc/y <<EOF', 'unquoted', 'EOF', 'sudo teeth /etc/z <<\'EOF\'', 'EOF'),
    'fixture.md'
  )
  assert.deepEqual(lib.heredocPayloads(b), [])
})

test('a tee heredoc that is never closed throws naming its target', () => {
  const [b] = runnableBlocks(block("sudo tee /etc/gaia/p.json > /dev/null <<'EOF'", 'no terminator'), 'fixture.md')
  assert.throws(() => lib.heredocPayloads(b), /\/etc\/gaia\/p\.json.*EOF/)
})

// systemd environment (D-18)

test('systemdRunArgs boots the labelled image privileged, with the host cgroup namespace and no published port', () => {
  const args = runner.systemdRunArgs('gaia-guide-x-ab12cd34')
  assert.deepEqual(args.slice(0, 5), ['run', '-d', '--name', 'gaia-guide-x-ab12cd34', '--label'])
  assert.equal(args[args.indexOf('--label') + 1], 'gaia-guide=1')
  assert.equal(runner.GUIDE_LABEL, 'gaia-guide=1')
  for (const flag of ['--privileged', '--cgroupns=host']) assert.ok(args.includes(flag), flag)
  assert.ok(args.includes('/sys/fs/cgroup:/sys/fs/cgroup:rw'))
  assert.deepEqual(args.filter((a) => a === '--tmpfs').length, 2)
  assert.ok(!args.includes('-p') && !args.includes('--publish') && !args.includes('-P'), 'nothing is published')
  assert.equal(args[args.length - 1], 'gaia-guide-systemd:local')
})

test('systemdExecArgs runs a block as the guide user in its home, one fresh bash -euo pipefail', () => {
  assert.deepEqual(runner.systemdExecArgs('c1', 'echo hi'), [
    'exec', '-u', 'reader', '-w', '/home/reader', 'c1', 'bash', '-euo', 'pipefail', '-c', 'echo hi'
  ])
  assert.equal(runner.systemdContainerName('deployment-systemd', 'ab12cd34'), 'gaia-guide-deployment-systemd-ab12cd34')
})

test('the host fallback is allowed only with CI=true on a Linux host with systemd', () => {
  const ok = { ci: 'true', platform: 'linux', hostHasSystemd: true }
  assert.equal(runner.systemdHostFallbackAllowed(ok), true)
  assert.equal(runner.systemdHostFallbackAllowed({ ...ok, ci: undefined }), false, 'a developer machine has no CI')
  assert.equal(runner.systemdHostFallbackAllowed({ ...ok, ci: 'false' }), false)
  assert.equal(runner.systemdHostFallbackAllowed({ ...ok, ci: '1' }), false)
  assert.equal(runner.systemdHostFallbackAllowed({ ...ok, platform: 'darwin' }), false)
  assert.equal(runner.systemdHostFallbackAllowed({ ...ok, hostHasSystemd: false }), false)
})

test('a systemd spec needs the Linux binary for its gaia download key and never --binary', async () => {
  const page = block('# step: download gaia=./gaia') + '\n' + block('echo ok') + fence('text', 'ok')
  const dir = await mkdtemp(path.join(os.tmpdir(), 'gaia-systemdkey-'))
  try {
    const pagePath = path.join(dir, 'page.md')
    await writeFile(pagePath, page)
    await writeFile(
      path.join(dir, 'fixture.yaml'),
      `source: ${pagePath}\nenv: systemd\nafter: []\nteardown: ""\ntimeout_seconds: 60\n`
    )
    const result = await runner.runGuide('fixture', { guidesDir: dir, platform: 'darwin', binary: process.execPath, log: () => {} })
    assert.equal(result.ok, false)
    assert.match(result.reason, /--linux-binary/)
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})

test('specs of one run must share an env', async () => {
  const dir = await mkdtemp(path.join(os.tmpdir(), 'gaia-mixedenv-'))
  try {
    const pagePath = path.join(dir, 'page.md')
    await writeFile(pagePath, block('echo ok') + fence('text', 'ok'))
    await writeFile(path.join(dir, 'base.yaml'), `source: ${pagePath}\nenv: dir\nafter: []\nteardown: ""\ntimeout_seconds: 60\n`)
    await writeFile(path.join(dir, 'top.yaml'), `source: ${pagePath}\nenv: systemd\nafter: [base]\nteardown: ""\ntimeout_seconds: 60\n`)
    const result = await runner.runGuide('top', { guidesDir: dir, binary: process.execPath, linuxBinary: process.execPath, log: () => {} })
    assert.equal(result.ok, false)
    assert.match(result.reason, /share an env/)
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})
