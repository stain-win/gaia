// Static half of the lost-certificate proof (D-26, plan 04-03).
//
// data/guides/clients-revoke.yaml runs test/guides/clients-revoke.md in CI, on
// the hero stack. It revokes a client, so it is not run from a developer agent's
// shell; this file checks without Docker that the spec loads, that its blocks
// meet the block contract and fail on an unexpected success, and that the page
// follows the procedure /troubleshooting/cert.valid publishes.
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import { loadSpecs } from '../scripts/run-guide.mjs'
import { chainProblems, runnableBlocks, validateBlock } from '../scripts/lib/extract-commands.mjs'

const APP_DIR = fileURLToPath(new URL('..', import.meta.url))
const PAGE = 'test/guides/clients-revoke.md'
const PROCEDURE_PAGE = 'content/troubleshooting/cert.valid.md'
const PROCEDURE_HEADING = '## The client is registered and its certificate or key is lost'

const read = (file) => readFile(path.join(APP_DIR, file), 'utf8')
const blocksOf = async (file) => runnableBlocks(await read(file), file)

/** The `clients x` and `secrets x` commands of a text, in the order written. */
const verbs = (code) => [...code.matchAll(/\b(?:gaia|admin) ((?:clients|secrets) [a-z-]+)/g)].map((m) => m[1])

/** The commands of the published procedure: the sh blocks of its section. */
async function procedureVerbs() {
  const lines = (await read(PROCEDURE_PAGE)).split('\n')
  const start = lines.indexOf(PROCEDURE_HEADING)
  assert.notEqual(start, -1, `${PROCEDURE_PAGE} has no procedure heading`)
  const length = lines.slice(start + 1).findIndex((l) => l.startsWith('## '))
  const end = length === -1 ? lines.length : start + 1 + length
  const blocks = (await blocksOf(PROCEDURE_PAGE)).filter((b) => b.line > start + 1 && b.line <= end)
  return blocks.flatMap((b) => verbs(b.code))
}

test('the clients-revoke spec runs the test page after the Compose guide', async () => {
  const found = (await loadSpecs()).find((s) => s.name === 'clients-revoke')
  assert.ok(found, 'data/guides/clients-revoke.yaml is not listed')
  assert.equal(found.spec.source, PAGE, 'the page stays outside content/, so it is never published')
  assert.equal(found.spec.env, 'dir')
  assert.deepEqual(found.spec.after, ['deployment-docker-compose'])
  assert.equal(found.spec.teardown, '')
})

test('every block of the page meets the block contract', async () => {
  const blocks = await blocksOf(PAGE)
  assert.deepEqual(blocks.flatMap(validateBlock), [])
  assert.deepEqual(chainProblems(blocks, PAGE), [])
})

test('the page follows the cert.valid procedure in order', async () => {
  const published = await procedureVerbs()
  assert.deepEqual(published, ['clients revoke', 'clients register', 'secrets import'])

  const run = (await blocksOf(PAGE)).flatMap((b) => verbs(b.code))
  const fromRevoke = run.slice(run.indexOf('clients revoke'))
  // A step run twice (refused and then confirmed) is one step.
  assert.deepEqual(
    fromRevoke.filter((verb, i) => verb !== fromRevoke[i - 1]),
    published
  )
})

test('revocation is tried without --yes before it is confirmed', async () => {
  const revokes = (await blocksOf(PAGE))
    .flatMap((b) => b.code.split('\n'))
    .filter((l) => l.includes('clients revoke'))
  assert.equal(revokes.length, 2)
  assert.ok(!revokes[0].includes('--yes'), revokes[0])
  assert.ok(revokes[0].startsWith('if out=$('), 'the refusal block must fail if the command succeeds')
  assert.ok(revokes[1].includes('--yes'), revokes[1])
})

test('a command that must fail fails its block when it succeeds', async () => {
  const expectingFailure = (await blocksOf(PAGE)).filter((b) => b.code.includes('if out=$('))
  assert.equal(expectingFailure.length, 3, 'revoke without --yes, the revoked read and the second registration')
  for (const block of expectingFailure) {
    assert.match(block.code, /^if out=\$\(.*2>&1\); then\n(?: {2}.*\n)* {2}exit 1\nfi$/m, `${PAGE}:${block.line}`)
  }
})
