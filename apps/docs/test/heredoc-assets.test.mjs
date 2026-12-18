// Heredoc assets (DOCS-04): a guide delivers a file by writing it through a
// `cat > <target> <<'EOF'` heredoc, and the spec's `assets` map names the
// repository file that heredoc must equal byte for byte. A payload that drifts
// from deploy/ fails here, not on a reader's machine.
//
// The helper is tested on fixtures first (a target the page never writes, a
// target written twice, a payload one byte off, a missing repository file), then
// the repo-wide assertion runs over every spec that declares `assets`.
import assert from 'node:assert/strict'
import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import * as lib from '../scripts/lib/extract-commands.mjs'
import * as runner from '../scripts/run-guide.mjs'

const APP_DIR = fileURLToPath(new URL('..', import.meta.url))
const REPO_ROOT = path.resolve(APP_DIR, '..', '..')

const fence = (lang, body) => '```' + lang + '\n' + body + '\n```\n'

/**
 * The problems of one spec's `assets` against its page: each target must be
 * written by exactly one heredoc, the payload must equal the repository file
 * byte for byte, and the repository file must exist.
 *
 * @param {{name: string, assets: Record<string, string>, blocks: object[], repoRoot: string}} input
 * @returns {Promise<string[]>}
 */
export async function assetProblems({ name, assets, blocks, repoRoot }) {
  const writes = new Map()
  for (const block of blocks) {
    for (const { target, payload } of lib.heredocPayloads(block)) {
      writes.set(target, [...(writes.get(target) ?? []), payload])
    }
  }
  const problems = []
  for (const [target, repoPath] of Object.entries(assets)) {
    const payloads = writes.get(target) ?? []
    if (payloads.length !== 1) {
      problems.push(`${name}: asset target ${target} must be written by exactly one heredoc, the page writes it ${payloads.length} times`)
      continue
    }
    let expected
    try {
      expected = await readFile(path.join(repoRoot, repoPath))
    } catch (err) {
      problems.push(`${name}: asset ${target} names ${repoPath}, which cannot be read (${err.code ?? err.message})`)
      continue
    }
    if (!Buffer.from(payloads[0]).equals(expected)) {
      problems.push(`${name}: the heredoc that writes ${target} differs from ${repoPath}`)
    }
  }
  return problems
}

const page = (...blocks) =>
  blocks.map((b) => fence('sh', ['cd ~/hero', '# Requires: none', ...b].join('\n'))).join('\n')

async function fixture(repoFiles) {
  const repoRoot = await mkdtemp(path.join(os.tmpdir(), 'gaia-assets-'))
  for (const [rel, text] of Object.entries(repoFiles)) await writeFile(path.join(repoRoot, rel), text)
  return repoRoot
}

const blocksOf = (md) => lib.runnableBlocks(md, 'fixture.md')

test('heredocPayloads returns each quoted-delimiter heredoc with its target resolved against cd', () => {
  const [block] = blocksOf(
    page([
      "cat > docker-compose.yml <<'EOF'",
      'name: hero',
      '  nested: "$HOME stays literal"',
      'EOF',
      "cat > ./conf/app.env <<'END'",
      'A=1',
      'END',
      "cat > /etc/abs.conf <<'EOF'",
      'x',
      'EOF'
    ])
  )
  assert.deepEqual(lib.heredocPayloads(block), [
    { target: '~/hero/docker-compose.yml', payload: 'name: hero\n  nested: "$HOME stays literal"\n' },
    { target: '~/hero/conf/app.env', payload: 'A=1\n' },
    { target: '/etc/abs.conf', payload: 'x\n' }
  ])
})

test('heredocPayloads returns nothing for a block without a heredoc, and keeps an empty payload empty', () => {
  const [plain, empty] = blocksOf(page(['echo hi'], ["cat > ~/a <<'EOF'", 'EOF']))
  assert.deepEqual(lib.heredocPayloads(plain), [])
  assert.deepEqual(lib.heredocPayloads(empty), [{ target: '~/a', payload: '' }])
})

test('heredocPayloads rejects a heredoc that is never closed', () => {
  const [block] = blocksOf(page(["cat > a <<'EOF'", 'no terminator']))
  assert.throws(() => lib.heredocPayloads(block), /EOF/)
})

test('a payload equal to the repository file passes', async () => {
  const repoRoot = await fixture({ 'compose.yml': 'a: 1\nb: 2\n' })
  try {
    const blocks = blocksOf(page(["cat > compose.yml <<'EOF'", 'a: 1', 'b: 2', 'EOF']))
    const problems = await assetProblems({ name: 's', assets: { '~/hero/compose.yml': 'compose.yml' }, blocks, repoRoot })
    assert.deepEqual(problems, [])
  } finally {
    await rm(repoRoot, { recursive: true, force: true })
  }
})

test('a mapped target the page never writes fails', async () => {
  const repoRoot = await fixture({ 'compose.yml': 'a: 1\n' })
  try {
    const blocks = blocksOf(page(["cat > other.yml <<'EOF'", 'a: 1', 'EOF']))
    const problems = await assetProblems({ name: 's', assets: { '~/hero/compose.yml': 'compose.yml' }, blocks, repoRoot })
    assert.equal(problems.length, 1)
    assert.match(problems[0], /~\/hero\/compose\.yml.*0 times/)
  } finally {
    await rm(repoRoot, { recursive: true, force: true })
  }
})

test('a target written by two heredocs fails', async () => {
  const repoRoot = await fixture({ 'compose.yml': 'a: 1\n' })
  try {
    const blocks = blocksOf(page(["cat > compose.yml <<'EOF'", 'a: 1', 'EOF'], ["cat > compose.yml <<'EOF'", 'a: 1', 'EOF']))
    const problems = await assetProblems({ name: 's', assets: { '~/hero/compose.yml': 'compose.yml' }, blocks, repoRoot })
    assert.equal(problems.length, 1)
    assert.match(problems[0], /2 times/)
  } finally {
    await rm(repoRoot, { recursive: true, force: true })
  }
})

test('a payload one byte off fails, including a missing final newline', async () => {
  const repoRoot = await fixture({ 'compose.yml': 'a: 1\nb: 2\n', 'nonl.yml': 'a: 1' })
  try {
    const off = blocksOf(page(["cat > compose.yml <<'EOF'", 'a: 1', 'b: 3', 'EOF']))
    const bad = await assetProblems({ name: 's', assets: { '~/hero/compose.yml': 'compose.yml' }, blocks: off, repoRoot })
    assert.equal(bad.length, 1)
    assert.match(bad[0], /differs from compose\.yml/)
    // A heredoc always ends its payload with a newline; a repository file without one cannot match.
    const nonl = blocksOf(page(["cat > nonl.yml <<'EOF'", 'a: 1', 'EOF']))
    const bad2 = await assetProblems({ name: 's', assets: { '~/hero/nonl.yml': 'nonl.yml' }, blocks: nonl, repoRoot })
    assert.equal(bad2.length, 1)
  } finally {
    await rm(repoRoot, { recursive: true, force: true })
  }
})

test('a repository file that does not exist fails naming it', async () => {
  const repoRoot = await fixture({})
  try {
    const blocks = blocksOf(page(["cat > compose.yml <<'EOF'", 'a: 1', 'EOF']))
    const problems = await assetProblems({ name: 's', assets: { '~/hero/compose.yml': 'deploy/gone.yml' }, blocks, repoRoot })
    assert.equal(problems.length, 1)
    assert.match(problems[0], /deploy\/gone\.yml/)
  } finally {
    await rm(repoRoot, { recursive: true, force: true })
  }
})

test('every guide spec that declares assets writes them byte-equal to the repository files', async (t) => {
  const specs = await runner.loadSpecs()
  const withAssets = specs.filter(({ spec }) => spec.assets !== undefined)
  const problems = []
  for (const { name, spec, sourcePath } of withAssets) {
    const file = path.relative(APP_DIR, sourcePath)
    const blocks = lib.runnableBlocks(await readFile(sourcePath, 'utf8'), file)
    problems.push(...(await assetProblems({ name, assets: spec.assets, blocks, repoRoot: REPO_ROOT })))
  }
  t.diagnostic(`checked ${withAssets.length} of ${specs.length} specs that declare assets`)
  assert.deepEqual(problems, [])
})
