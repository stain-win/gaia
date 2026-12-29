import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { matchErrors, matchGroup } from '../scripts/lib/error-match.mjs'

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

test('the option group escapes the excerpt and links the row', () => {
  const hostile = {
    id: 'x',
    surfaces: ['cli', 'daemon'],
    message: 'cannot read <file>',
    cause: '<img src=x onerror="alert(1)"> & \'more\'',
  }
  const group = matchGroup([hostile])
  assert.equal(group.meta?.title, 'Matching error')
  const [option] = group.sub_results
  assert.equal(option.url, '/troubleshooting/errors#x')
  // The theme renders the title as a text node and the excerpt as HTML, so
  // only the excerpt is escaped; an escaped title would show the entities.
  assert.equal(option.title, 'cannot read <file>')
  assert.equal(
    option.excerpt,
    'Printed by cli, daemon. &lt;img src=x onerror=&quot;alert(1)&quot;&gt; &amp; &#39;more&#39;'
  )
})

test('two matches are "Matching errors", and the group has an address of its own', () => {
  const group = matchGroup([locked, { ...locked, id: 'other' }])
  assert.equal(group.meta?.title, 'Matching errors')
  assert.ok(group.url.includes('#'), group.url)
  assert.ok(!group.sub_results.some((option) => option.url === group.url))
})
