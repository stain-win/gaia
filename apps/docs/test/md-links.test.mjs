import assert from 'node:assert/strict'
import { test } from 'node:test'
import { rewriteMdLinks } from '../scripts/lib/md-links.mjs'

const host = 'https://docs.example.test'
const pageUrls = new Set(['/', '/reference/cli', '/reference/cli/doctor', '/reference/cli/clients-register'])
const rewrite = (md) => rewriteMdLinks(md, { host, pageUrls })

test('a page link becomes an absolute .md URL', () => {
  assert.equal(rewrite('See [x](/reference/cli/doctor).\n'), `See [x](${host}/reference/cli/doctor.md).\n`)
})

test('the root page becomes /index.md', () => {
  assert.equal(rewrite('[home](/)\n'), `[home](${host}/index.md)\n`)
})

test('a fragment and a query are kept after the .md', () => {
  assert.equal(
    rewrite('[x](/reference/cli/doctor#flags) [y](/reference/cli/doctor?a=1#b) [z](/#top)\n'),
    `[x](${host}/reference/cli/doctor.md#flags) [y](${host}/reference/cli/doctor.md?a=1#b) [z](${host}/index.md#top)\n`
  )
})

test('a reference definition is rewritten the same way', () => {
  assert.equal(
    rewrite('[d]\n\n[d]: /reference/cli/doctor\n'),
    `[d]\n\n[d]: ${host}/reference/cli/doctor.md\n`
  )
  assert.equal(
    rewrite('[d]: /reference/cli/doctor#flags "Doctor"\n'),
    `[d]: ${host}/reference/cli/doctor.md#flags "Doctor"\n`
  )
})

test('a link title is left alone', () => {
  assert.equal(
    rewrite('[x](/reference/cli/doctor "the doctor")\n'),
    `[x](${host}/reference/cli/doctor.md "the doctor")\n`
  )
})

test('links that are not page links stay byte for byte', () => {
  const md = [
    '[a](/llms.txt)',
    '[b](/reference/cli/missing)',
    '[c](https://example.com/reference/cli/doctor)',
    '[d](//example.com/reference/cli/doctor)',
    '[e](#flags)',
    '[f](reference/cli/doctor)',
    '[g](mailto:a@example.com)',
    ''
  ].join('\n')
  assert.equal(rewrite(md), md)
})

test('link-like text in inline code and fenced code is not touched', () => {
  const md = [
    'Use `[x](/reference/cli/doctor)` as written.',
    '',
    '```md',
    '[x](/reference/cli/doctor)',
    '```',
    '',
    '~~~',
    '[x](/reference/cli/doctor)',
    '~~~',
    ''
  ].join('\n')
  assert.equal(rewrite(md), md)
})

test('a table row and a bullet whose link text is a code span change only in the destination', () => {
  const md = [
    '| Command | Summary |',
    '| --- | --- |',
    '| [`gaia clients register`](/reference/cli/clients-register) | Register a client |',
    '',
    '- [`gaia clients register`](/reference/cli/clients-register): Register a client',
    ''
  ].join('\n')
  assert.equal(
    rewrite(md),
    md.replaceAll('(/reference/cli/clients-register)', `(${host}/reference/cli/clients-register.md)`)
  )
})

test('link text with escapes and emphasis is kept as written', () => {
  const md = 'See [the \\[old\\] *doctor* page](/reference/cli/doctor) now.\n'
  assert.equal(rewrite(md), md.replace('(/reference/cli/doctor)', `(${host}/reference/cli/doctor.md)`))
})

test('several links on one line are all rewritten', () => {
  assert.equal(
    rewrite('[a](/reference/cli) and [b](/reference/cli/doctor) and [c](/llms.txt)\n'),
    `[a](${host}/reference/cli.md) and [b](${host}/reference/cli/doctor.md) and [c](/llms.txt)\n`
  )
})

test('a document with no page link is returned identical, and the result is stable', () => {
  const md = '# Title\n\nNo links here, only `code` and a [site](https://example.com).\n'
  assert.equal(rewrite(md), md)
  const withLink = 'A [link](/reference/cli/doctor).\n'
  assert.equal(rewrite(withLink), rewrite(withLink))
})

test('a rewritten document is not rewritten again', () => {
  const once = rewrite('[x](/reference/cli/doctor)\n')
  assert.equal(rewrite(once), once)
})
