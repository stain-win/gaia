// Site chrome regressions that no build output can prove on its own: the layout
// description is the llms.txt summary (UI-SPEC R6), the copy-page menu stays off
// (R1), the footer is the validated build stamp and nothing else (D-17, R5), and
// the custom 404 page carries no styling of its own (R4). `app/*.jsx` is JSX, so
// `node --test` reads it as text instead of importing it.
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'
import { SUMMARY } from '../scripts/build-agent-surface.mjs'
import { footerText } from '../scripts/lib/stamp.mjs'

const read = (rel) => readFile(new URL(rel, import.meta.url), 'utf8')

// The string literal that follows `description:` (single, double or backtick
// quotes, optionally on the next line), or undefined when there is none.
export function descriptionLiteral(source) {
  const m = /\bdescription:\s*(?:'((?:[^'\\]|\\.)*)'|"((?:[^"\\]|\\.)*)"|`((?:[^`\\]|\\.)*)`)/.exec(source)
  if (!m) return undefined
  return (m[1] ?? m[2] ?? m[3]).replace(/\\(['"`\\])/g, '$1')
}

test('the description extractor reads a literal after a line break and rejects a missing one', () => {
  assert.equal(descriptionLiteral("export const metadata = {\n  description:\n    'A b.'\n}"), 'A b.')
  assert.equal(descriptionLiteral('export const metadata = { description: "A b." }'), 'A b.')
  assert.equal(descriptionLiteral("export const metadata = { title: 'x' }"), undefined)
  // A concatenation is not one literal: only its first part is seen, so it cannot equal the summary.
  assert.notEqual(descriptionLiteral("{ description: 'A ' + 'b.' }"), 'A b.')
})

test('R6: the layout metadata.description is the llms.txt summary', async () => {
  assert.ok(SUMMARY.length > 0, 'SUMMARY must not be empty')
  const layout = await read('../app/layout.jsx')
  assert.equal(descriptionLiteral(layout), SUMMARY)
})

test('R1: the layout turns the copy-page menu off exactly once', async () => {
  const layout = await read('../app/layout.jsx')
  assert.equal(layout.split('copyPageButton={false}').length - 1, 1)
  assert.doesNotMatch(layout, /copyPageButton=\{true\}/)
})

test('R5: the footer text is the validated stamp, cut to 7 commit characters', () => {
  assert.equal(footerText('v0.0.0-test', '0123456789abcdef'), 'Gaia docs · v0.0.0-test (0123456)')
  assert.equal(footerText('dev', 'unknown'), 'Gaia docs · dev (unknown)')
  assert.equal(footerText('v1', 'abc'), 'Gaia docs · v1 (abc)')
})

test('R5: a version or commit that is not tag- or hash-shaped is refused, never rendered', () => {
  for (const bad of ['', 'a b', 'a\nb', '<b>x</b>', '[x](y)', '-x', 'x'.repeat(101), undefined, null]) {
    assert.throws(() => footerText(bad, 'abc1234'), /DOCS_VERSION/, JSON.stringify(bad))
    assert.throws(() => footerText('v1', bad), /DOCS_COMMIT/, JSON.stringify(bad))
  }
})

test('R5: the layout builds its footer from footerText and the placeholder text is gone', async () => {
  const layout = await read('../app/layout.jsx')
  assert.match(layout, /footerText\(/)
  assert.match(layout, /process\.env\.DOCS_VERSION/)
  assert.match(layout, /process\.env\.DOCS_COMMIT/)
  assert.doesNotMatch(layout, /Gaia documentation/)
})

test('the layout imports the theme stylesheet and then target-row.css, and no other', async () => {
  const layout = await read('../app/layout.jsx')
  const sheets = [...layout.matchAll(/['"]([^'"]*\.css)['"]/g)].map((m) => m[1])
  assert.deepEqual(sheets, ['nextra-theme-docs/style.css', './target-row.css'])
})

// The selectors of a stylesheet that nests nothing: the text before each `{`.
// An at-rule shows up as a selector of its own, so it fails the comparison too.
const selectors = (css) =>
  [...css.replace(/\/\*[\s\S]*?\*\//g, '').matchAll(/([^{}]*)\{/g)].map((m) => m[1].trim())

test('target-row.css holds exactly one rule, for tr:target', async () => {
  // A missing file reads as no rules, so the failure names what is wanted.
  const css = await read('../app/target-row.css').catch((error) => {
    if (error.code === 'ENOENT') return ''
    throw error
  })
  assert.deepEqual(selectors(css), ['tr:target'])
  assert.doesNotMatch(css, /@import/)
})

// The highlight is that one rule (D-15): no script paints a row. A text check,
// so it covers the two files that run in the browser for it.
test('the layout and the search wrapper set no style and no class', async () => {
  for (const file of ['../app/layout.jsx', '../components/error-search.jsx']) {
    assert.doesNotMatch(await read(file), /style=|\.style\b|className|classList|setAttribute|<style/, file)
  }
})

test('R4: not-found.jsx is the theme NotFoundPage with the contract copy and no styling', async () => {
  const page = await read('../app/not-found.jsx')
  assert.match(page, /NotFoundPage/)
  assert.match(page, /useMDXComponents/)
  assert.match(page, /404: Page not found/)
  assert.match(page, /Report a broken link on GitHub/)
  assert.match(page, /There is no page at this URL\./)
  assert.match(page, /href="\/reference"/)
  assert.match(page, /href="\/llms\.txt"/)
  assert.doesNotMatch(page, /import .*\.css|style=|className|fontSize|fontWeight/)
})
