import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { matchErrors } from '../scripts/lib/error-match.mjs'

const locked = {
  id: 'daemon-locked',
  surfaces: ['daemon'],
  message: 'daemon is locked',
  cause: 'The daemon has no master key in memory.',
}
const entry = (id, message) => ({ id, surfaces: ['daemon'], message, cause: 'Because.' })
const ids = (query, entries = [locked]) => matchErrors(query, entries).map((hit) => hit.id)

test('the bare message finds its row', () => {
  assert.deepEqual(ids('daemon is locked'), ['daemon-locked'])
})

test('the grpc-go form finds the row', () => {
  assert.deepEqual(ids('rpc error: code = FailedPrecondition desc = daemon is locked'), ['daemon-locked'])
})

test('a box-drawn paste of several lines finds the row', () => {
  const pasted = [
    '╭─ Error ──────────────────╮',
    '│ rpc error: code =        │',
    '│ FailedPrecondition desc  │',
    '│ = Daemon is              │',
    '│ Locked                   │',
    '╰──────────────────────────╯',
  ].join('\n')
  assert.deepEqual(ids(pasted), ['daemon-locked'])
})

test('a part of a message, or nothing at all, finds nothing', () => {
  assert.deepEqual(ids('daemon'), [])
  assert.deepEqual(ids(''), [])
  assert.deepEqual(ids(' │ ─ '), [])
})

test('the generated data finds the row too', () => {
  const generated = JSON.parse(readFileSync(new URL('../generated/errors.json', import.meta.url), 'utf8'))
  assert.equal(matchErrors('daemon is locked', generated)[0]?.id, 'daemon-locked')
})

test('a slot takes any text, and the literal parts have to come in order', () => {
  const entries = [entry('client-missing', 'client <client name> does not exist')]
  assert.deepEqual(ids('Error: client web-app does not exist', entries), ['client-missing'])
  assert.deepEqual(ids('does not exist: client web-app', entries), [])
})

test('a template with almost no literal text does not match everything', () => {
  assert.deepEqual(ids('open /tmp/x: is a directory', [entry('short', '<path>: <reason>')]), [])
})

test('at most three rows, the longest literal match first', () => {
  const entries = [
    entry('a', 'secret not'),
    entry('b', 'secret not found'),
    entry('c', 'secret not found in namespace'),
    entry('d', 'not found in namespace <name>'),
  ]
  assert.deepEqual(ids('secret not found in namespace prod', entries), ['c', 'd', 'b'])
})

// The messages in the fixtures were printed by the programs named in their source,
// against a scratch daemon. Home paths are replaced; the rest is as printed.
const read = (path) => JSON.parse(readFileSync(new URL(path, import.meta.url), 'utf8'))
const rows = read('../generated/errors.json')
const pasted = read('./fixtures/paste-errors.json')
const first = (query) => matchErrors(query, rows)[0]?.id
const named = (fixture) => `${fixture.source.program} ${fixture.source.situation} (${fixture.source.version})`
const notFirst = (read) =>
  pasted
    .map((fixture) => [named(fixture), fixture.id, first(read(fixture))])
    .filter(([, want, got]) => got !== want)
    .map(([name, want, got]) => `${name}: want ${want}, got ${got}`)

test('every captured message says where it came from and names a row of the table', () => {
  const known = new Set(rows.map((row) => row.id))
  for (const fixture of pasted) {
    assert.ok(fixture.text, 'a fixture has no text')
    assert.ok(fixture.source.program && fixture.source.version && fixture.source.situation, fixture.text)
    assert.ok(known.has(fixture.id), `${named(fixture)}: no row ${fixture.id}`)
    assert.ok(fixture.partial || fixture.noPartial, `${named(fixture)}: no part and no reason`)
  }
})

test('the captured messages cover every program and situation', () => {
  const all = (field) => [...new Set(pasted.map((fixture) => fixture.source[field]))].sort()
  assert.deepEqual(all('program'), ['cli', 'doctor', 'go', 'js', 'rust'])
  assert.deepEqual(all('situation'), [
    'cli-box',
    'client-not-registered',
    'client-revoked',
    'daemon-locked',
    'daemon-stopped',
    'doctor-output',
    'policy-denied',
    'unknown-secret',
    'unreadable-key',
    'wrong-ca',
    'wrong-cert-path',
  ])
})

test('a revoked client is covered for each client library, and for both Rust versions', () => {
  const revoked = pasted.filter(
    (fixture) => fixture.source.situation === 'client-revoked' && fixture.text.includes('client has been revoked'),
  )
  const versions = (program) =>
    new Set(revoked.filter((fixture) => fixture.source.program === program).map((fixture) => fixture.source.version))
  assert.deepEqual([versions('go').size, versions('js').size, versions('rust').size], [1, 1, 2])
  assert.deepEqual(revoked.filter((fixture) => fixture.id !== 'client-revoked').map(named), [])
})

test('each captured message finds its row first', () => {
  assert.deepEqual(notFirst((fixture) => fixture.text), [])
})

test('a part of a captured message finds the same row first', () => {
  assert.deepEqual(notFirst((fixture) => fixture.partial ?? fixture.text), [])
})

test('a captured message with another path, name and date finds the same row first', () => {
  const elsewhere = (text) =>
    `2027-01-02T08:09:10Z billing | ${text}`
      .replaceAll('/home/app', '/srv/billing')
      .replaceAll('paste-reader', 'billing-api')
      .replaceAll('missing_token', 'api_key')
      .replaceAll('62628', '50051')
  assert.deepEqual(notFirst((fixture) => elsewhere(fixture.text)), [])
})

test('the message an error marker introduces is listed before a longer wrapper', () => {
  const entries = [entry('wrapper', 'failed to verify the connection: <error>'), entry('cause', 'daemon is locked')]
  for (const printed of [
    'rpc error: code = FailedPrecondition desc = daemon is locked',
    '9 FAILED_PRECONDITION: daemon is locked',
    'status: FailedPrecondition, message: "daemon is locked"',
    '[fail]  database.unlocked  daemon is locked',
  ]) {
    assert.deepEqual(ids(`failed to verify the connection: ${printed}`, entries), ['cause', 'wrapper'], printed)
  }
  assert.deepEqual(ids('failed to verify the connection: daemon is locked', entries), ['wrapper', 'cause'])
})

test('of two messages that differ in case only, the one written as pasted is first', () => {
  const entries = [entry('go', 'failed to connect: <error>'), entry('js', 'Failed to connect: <error>')]
  assert.deepEqual(ids('Error: Failed to connect: no answer', entries), ['js', 'go'])
  assert.deepEqual(ids('failed to connect: no answer', entries), ['go', 'js'])
})
