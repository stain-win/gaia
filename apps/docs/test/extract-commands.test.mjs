// Block rules, spec schema and the three DOCS-02 edges of the guide runner
// (D-10, DOCS-02): ordering, empty and adjacency. The pure helpers of
// scripts/lib/extract-commands.mjs are tested on good and bad input first; the
// adjacency edge spawns the real runner on a fixture page.
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { mkdtemp, rm, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import * as lib from '../scripts/lib/extract-commands.mjs'

const { parseDownload, parseRequires, runnableBlocks, validateBlock, validateSpec } = lib

const RUN_GUIDE = fileURLToPath(new URL('../scripts/run-guide.mjs', import.meta.url))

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

// spec schema

const goodSpec = () => ({ source: 'content/x.md', env: 'dir', after: [], teardown: '', timeout_seconds: 60 })

test('validateSpec accepts a complete spec', () => {
  const spec = goodSpec()
  assert.equal(validateSpec(spec, 'x'), spec)
})

test('validateSpec rejects an unknown key', () => {
  assert.throws(() => validateSpec({ ...goodSpec(), colour: 'red' }, 'x'), /colour/)
})

test('validateSpec rejects an env other than dir', () => {
  assert.throws(() => validateSpec({ ...goodSpec(), env: 'host' }, 'x'), /env/)
})

test('validateSpec rejects a non-array after', () => {
  assert.throws(() => validateSpec({ ...goodSpec(), after: 'quickstart' }, 'x'), /after/)
})

test('validateSpec rejects a spec name with uppercase', () => {
  assert.throws(() => validateSpec(goodSpec(), 'Quickstart'), /\^\[a-z0-9-\]\+\$/)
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
