import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import path from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { renderCaddyfile } from '../scripts/gen-caddyfile.mjs'
import { parseRedirects, redirectDirectives, twinOf } from '../scripts/lib/redirects.mjs'

const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const TEMPLATE = await readFile(path.join(appDir, 'Caddyfile.tmpl'), 'utf8')
const MARKER_LINE = '\t# {{REDIRECTS}}\n'

test('the template carries the marker once, before the trailing-slash rule and the handlers', () => {
  assert.equal(TEMPLATE.split(MARKER_LINE).length, 2)
  const marker = TEMPLATE.indexOf('{{REDIRECTS}}')
  assert.ok(marker < TEMPLATE.indexOf('@trailing'))
  assert.ok(marker < TEMPLATE.indexOf('handle @md_root'))
})

test('an empty redirects file renders the template minus the marker line', () => {
  assert.equal(renderCaddyfile(TEMPLATE, ''), TEMPLATE.replace(MARKER_LINE, ''))
  assert.equal(renderCaddyfile(TEMPLATE), TEMPLATE.replace(MARKER_LINE, ''))
  assert.equal(renderCaddyfile(TEMPLATE, '# only a comment\n\n'), TEMPLATE.replace(MARKER_LINE, ''))
})

test('a valid line renders the page redirect and its .md twin where the marker was', () => {
  const out = renderCaddyfile(TEMPLATE, '/old /reference/cli\n')
  assert.equal(
    out,
    TEMPLATE.replace(MARKER_LINE, '\tredir /old /reference/cli permanent\n\tredir /old.md /reference/cli.md permanent\n')
  )
  assert.ok(!out.includes('{{REDIRECTS}}'))
  // Evaluated before the trailing-slash rule and every handler.
  assert.ok(out.indexOf('redir /old ') < out.indexOf('@trailing'))
  assert.ok(out.indexOf('redir /old ') < out.indexOf('handle @md_root'))
})

test('a root target maps the twin to /index.md', () => {
  const out = renderCaddyfile(TEMPLATE, '/start /\n')
  assert.match(out, /^\tredir \/start \/ permanent$/m)
  assert.match(out, /^\tredir \/start\.md \/index\.md permanent$/m)
  assert.equal(twinOf('/'), '/index.md')
  assert.equal(twinOf('/reference/cli'), '/reference/cli.md')
})

test('several lines render in file order, two directives each', () => {
  const out = renderCaddyfile(TEMPLATE, '/a /reference/cli\n# c\n/b.c /reference/config\n')
  const redirs = out.split('\n').filter((l) => l.startsWith('\tredir /'))
  assert.deepEqual(redirs.map((l) => l.trim()), [
    'redir /a /reference/cli permanent',
    'redir /a.md /reference/cli.md permanent',
    'redir /b.c /reference/config permanent',
    'redir /b.c.md /reference/config.md permanent'
  ])
})

test('the redirects text is never interpreted as a replacement pattern', () => {
  // `$&`-style sequences are rejected by the parser; the render also uses a function replacer.
  assert.throws(() => renderCaddyfile(TEMPLATE, '/a$& /reference/cli\n'), /line 1/)
})

test('an invalid line throws, naming each offending line', () => {
  assert.throws(
    () => renderCaddyfile(TEMPLATE, '/ok /reference/cli\nhttps://evil.example/x /reference/cli\n/a b c\n'),
    (err) => /line 2:/.test(err.message) && /line 3:/.test(err.message) && !/line 1:/.test(err.message)
  )
})

test('a template without the marker throws', () => {
  assert.throws(() => renderCaddyfile('a {\n}\n', ''), /marker/)
})

test('the existing hardened @trailing rule is untouched by rendering', () => {
  const out = renderCaddyfile(TEMPLATE, '/old /reference/cli\n')
  const trailing = (text) => text.split('\n').filter((l) => /@trailing|re\.trailing/.test(l))
  assert.deepEqual(trailing(out), trailing(TEMPLATE))
  assert.equal(trailing(out).length, 2)
})

// A value the parser accepts must be exactly one token in the rendered line.
// Feed the parser a corpus of hostile strings and random strings over a hostile
// alphabet; whatever it accepts must render to exactly `redir <from> <to> permanent`
// with no extra token, and the rendered Caddyfile line must be the expected one.
const DIRECTIVE = /^\tredir (\/[a-z0-9][a-z0-9._/-]*) (\/(?:[a-z0-9][a-z0-9._/-]*)?) permanent$/

function assertSafeRender(entries) {
  const out = renderCaddyfile(TEMPLATE, entries.map((e) => `${e.from} ${e.to}\n`).join(''))
  const added = out.split('\n').filter((l) => /^\tredir \//.test(l))
  assert.equal(added.length, entries.length * 2)
  for (const line of added) {
    assert.match(line, DIRECTIVE)
    assert.equal(line.trim().split(/\s+/).length, 4, `extra token in ${JSON.stringify(line)}`)
  }
  // Nothing else in the file changed: removing the redirect lines gives the template back.
  assert.equal(out.split('\n').filter((l) => !/^\tredir \//.test(l)).join('\n'), TEMPLATE.replace(MARKER_LINE, ''))
}

test('everything the parser accepts renders as exactly one safe directive line', () => {
  const hostile = ['\\', '%', '#', '?', '"', "'", '`', '$', '{', '}', '*', '@', ':', ';', '\u00a0', '\u2028', '\0', '\n', '\r', ' ', '\t', 'A', '~', '<', '>', '(', ')', '|', '&', '=', '!', ',', '//', '..', '/.']
  const safe = ['/', 'a', 'b', 'c', '0', '9', '.', '-', '_', 'cli', 'md', '/ref/']
  let seed = 0x9e3779b9
  const next = () => {
    seed ^= seed << 13
    seed ^= seed >>> 17
    seed ^= seed << 5
    return (seed >>> 0) / 0x100000000
  }
  const pick = (list) => list[Math.floor(next() * list.length)]
  // Mostly safe characters, with an occasional hostile one, so both acceptance
  // and rejection are exercised.
  const make = () => {
    let value = '/'
    const len = 1 + Math.floor(next() * 10)
    for (let j = 0; j < len; j++) value += next() < 0.08 ? pick(hostile) : pick(safe)
    return value
  }
  const accepted = []
  let rejected = 0
  for (let i = 0; i < 20000; i++) {
    const { entries, errors } = parseRedirects(`${make()} ${make()}\n`)
    for (const e of entries) accepted.push(e)
    if (errors.length > 0) rejected++
  }
  assert.ok(rejected > 1000, `the corpus must exercise rejection (${rejected})`)
  assert.ok(accepted.length > 1000, `the corpus must exercise acceptance too (${accepted.length})`)
  // Each accepted entry on its own, so one bad value cannot hide behind a good one.
  for (const e of accepted) {
    assert.deepEqual(redirectDirectives([e]).map((l) => l.split(' ').length), [4, 4])
    assertSafeRender([e])
  }
})

test('hostile lines never reach the rendered Caddyfile', () => {
  const lines = [
    'https://evil.example/x /reference/cli',
    '//evil.example /reference/cli',
    '/old //evil.example',
    '/old /\\evil.example',
    '/\\evil.example /reference/cli',
    '/old /reference/cli\r/evil /reference/cli',
    '/old /reference/cli {',
    '/old /reference/cli\n}\nrespond "pwned"',
    '/old /{http.request.host}',
    '/old /reference/cli$',
    '/old /a%2f',
    '/old /a#b',
    '/old /a?b',
    '/old "x"',
    '/old `x`'
  ]
  for (const line of lines) {
    let rendered
    try {
      rendered = renderCaddyfile(TEMPLATE, `${line}\n`)
    } catch {
      continue
    }
    // Accepted only if it reduced to plain safe lines; "pwned" or "evil" must not appear.
    assert.ok(!/pwned|evil|\{http/.test(rendered), JSON.stringify(line))
    assertSafeRender(parseRedirects(`${line}\n`).entries)
  }
})

test('redirectDirectives refuses an unsafe entry even if the parser was bypassed', () => {
  assert.throws(() => redirectDirectives([{ from: '/old', to: '/a b' }]), /unsafe/)
  assert.throws(() => redirectDirectives([{ from: '/old', to: '//evil.example' }]), /unsafe/)
  assert.throws(() => redirectDirectives([{ from: '/old\n', to: '/a' }]), /unsafe/)
  assert.throws(() => redirectDirectives([{ from: '/{x}', to: '/a' }]), /unsafe/)
})

test('the committed redirects.txt parses cleanly', async () => {
  const { errors } = parseRedirects(await readFile(path.join(appDir, 'redirects.txt'), 'utf8'))
  assert.deepEqual(errors, [])
})
