import { test } from 'node:test'
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { appendFileSync, copyFileSync, cpSync, existsSync, mkdtempSync, realpathSync, rmSync, symlinkSync } from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { checkContent } from '../scripts/check-content.mjs'
import { listPages } from '../scripts/lib/pages.mjs'

const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

const md = (text) => checkContent(text, { mdx: false })
const mdx = (text) => checkContent(text, { mdx: true })

test('md: raw angle-bracket placeholder is rejected and names the line', () => {
  const errors = md('# Title\n\nUsage: gaia clients register <name>\n')
  assert.equal(errors.length, 1)
  assert.match(errors[0], /^line 3: /)
  assert.match(errors[0], /raw HTML/)
})

test('md: first-line placeholder is reported as line 1', () => {
  const errors = md('gaia clients register <name>\n')
  assert.equal(errors.length, 1)
  assert.match(errors[0], /^line 1: /)
})

test('md: escaped placeholder passes', () => {
  assert.deepEqual(md('gaia clients register \\<name\\>\n'), [])
})

test('md: placeholder inside a code span or fence passes', () => {
  assert.deepEqual(md('Run `gaia clients register <name>` now.\n'), [])
  assert.deepEqual(md('```text\ngaia clients register <name>\n```\n'), [])
})

test('md: frontmatter does not shift line numbers', () => {
  const errors = md('---\ntitle: t\ndescription: d\n---\n\n<b>x</b>\n')
  assert.ok(errors.length >= 1)
  assert.match(errors[0], /^line 6: /)
})

test('md: HTML comments are rejected', () => {
  assert.equal(md('text\n\n<!-- hidden -->\n').length, 1)
})

test('mdx: unknown component is rejected', () => {
  const errors = mdx('# T\n\n<Bogus />\n')
  assert.equal(errors.length, 1)
  assert.match(errors[0], /^line 3: /)
  assert.match(errors[0], /Bogus/)
})

test('mdx: allowlisted components pass', () => {
  const src = [
    "import { Callout, Tabs } from 'nextra/components'",
    '',
    '<Callout type="info">Note</Callout>',
    '',
    '<Tabs items={[]}>',
    '  <Tabs.Tab>One</Tabs.Tab>',
    '</Tabs>',
    ''
  ].join('\n')
  const errors = mdx(src)
  // `items={[]}` is an attribute expression, not a flow/text expression node.
  // An array of string literals (here empty) is the one expression allowed.
  assert.deepEqual(errors, [])
})

test('mdx: body expressions are rejected', () => {
  const errors = mdx('# T\n\n{1 + 1}\n')
  assert.equal(errors.length, 1)
  assert.match(errors[0], /^line 3: /)
  assert.match(errors[0], /expression/)
})

test('mdx: inline expressions are rejected', () => {
  assert.equal(mdx('# T\n\nvalue {1 + 1} here\n').length, 1)
})

test("mdx: named import from nextra/components passes", () => {
  assert.deepEqual(mdx("import { Callout } from 'nextra/components'\n\n# T\n"), [])
})

test('mdx: import from another module is rejected', () => {
  const errors = mdx("import { Callout } from 'evil-pkg'\n\n# T\n")
  assert.equal(errors.length, 1)
  assert.match(errors[0], /^line 1: /)
})

test('mdx: import of a non-allowlisted name is rejected', () => {
  const errors = mdx("import { Steps } from 'nextra/components'\n\n# T\n")
  assert.equal(errors.length, 1)
  assert.match(errors[0], /Steps/)
})

test('mdx: default and export statements are rejected', () => {
  assert.equal(mdx("import x from 'nextra/components'\n\n# T\n").length, 1)
  assert.equal(mdx('export const a = 1\n\n# T\n').length, 1)
})

test('mdx: an unclosed placeholder tag is reported, not thrown', () => {
  const errors = mdx('Usage: gaia clients register <name>\n')
  assert.equal(errors.length, 1)
  assert.match(errors[0], /^line 1: /)
})

test('every committed page passes the content gate', async () => {
  const pages = await listPages(appDir)
  assert.ok(pages.length > 0, 'expected pages under content/')
  const failures = []
  for (const page of pages) {
    for (const error of checkContent(page.body, { mdx: page.mdx })) {
      failures.push(`${page.file}: ${error}`)
    }
  }
  assert.deepEqual(failures, [])
})

test('script mode prints file:line and exits 1 on a planted placeholder', () => {
  // In a copy of the app, never in content/ itself: other test files read that
  // tree at the same time and would trip over the planted page.
  const copy = realpathSync(mkdtempSync(path.join(os.tmpdir(), 'gaia-gate-')))
  try {
    for (const dir of ['scripts', 'content']) cpSync(path.join(appDir, dir), path.join(copy, dir), { recursive: true })
    symlinkSync(path.join(appDir, 'node_modules'), path.join(copy, 'node_modules'), 'dir')
    const scratch = path.join(copy, 'content', 'reference', 'cli', 'zz-gate-scratch.md')
    copyFileSync(path.join(copy, 'content', 'reference', 'cli', 'status.md'), scratch)
    appendFileSync(scratch, '\nUsage: gaia clients register <name>\n')
    const run = spawnSync(process.execPath, [path.join(copy, 'scripts', 'check-content.mjs')], {
      cwd: copy,
      encoding: 'utf8'
    })
    assert.equal(run.status, 1)
    assert.match(run.stderr + run.stdout, /content\/reference\/cli\/zz-gate-scratch\.md:\d+: /)
  } finally {
    rmSync(copy, { recursive: true, force: true })
    assert.equal(existsSync(copy), false)
  }
})

// --- Parser parity with the renderer (GFM) ---------------------------------
// Nextra renders with remark-gfm. The gate must parse the same way, or
// constructs that only exist under GFM hide raw HTML from it.

test('md: raw HTML inside a GFM footnote definition is rejected', () => {
  // Without GFM line 3 is a link reference definition whose destination is
  // the angle-bracketed text, so the tree holds no html node at all.
  const source = 'Text[^1]\n\n[^1]: <img src=x onerror=alert(1)>\n'
  for (const check of [md, mdx]) {
    const errors = check(source)
    assert.ok(errors.length >= 1, 'footnote HTML slipped through')
    assert.match(errors.join('\n'), /line 3: /)
  }
})

test('md: raw HTML inside a GFM table cell is rejected', () => {
  const errors = md('| a | b |\n| - | - |\n| x | <b>y</b> |\n')
  assert.ok(errors.length >= 1)
  assert.match(errors[0], /^line 3: /)
})

test('md: GFM tables, task lists, strikethrough and footnotes without HTML pass', () => {
  const source =
    '| Flag | Default |\n| ---- | ------- |\n| `--dir` | `./gaia-dev` |\n\n' +
    '- [x] done\n- [ ] todo\n\n~~old~~ new[^n]\n\n[^n]: A plain note.\n'
  assert.deepEqual(md(source), [])
  assert.deepEqual(mdx(source), [])
})

// --- Attributes of allowlisted components ----------------------------------

test('mdx: the documented props of allowlisted components pass', () => {
  assert.deepEqual(mdx('<Callout type="info">\nText\n</Callout>\n'), [])
  assert.deepEqual(mdx('<Callout>\nText\n</Callout>\n'), [])
  assert.deepEqual(
    mdx(
      "<Tabs items={['Browser', \"Agent\"]} defaultIndex=\"1\">\n<Tabs.Tab>\nA\n</Tabs.Tab>\n<Tabs.Tab>\nB\n</Tabs.Tab>\n</Tabs>\n"
    ),
    []
  )
})

test('mdx: a spread attribute on an allowlisted component is rejected', () => {
  const errors = mdx('<Callout {...props}>\nText\n</Callout>\n')
  assert.equal(errors.length, 1)
  assert.match(errors[0], /^line 1: /)
  assert.match(errors[0], /spread/)
})

test('mdx: an unknown attribute on an allowlisted component is rejected', () => {
  for (const source of [
    '<Callout dangerouslySetInnerHTML={{ __html: "<b>x</b>" }}>\nText\n</Callout>\n',
    '<Callout onClick={() => fetch("https://example.com")}>\nText\n</Callout>\n',
    '<Callout className="x">\nText\n</Callout>\n',
    '<Callout emoji={<img src="x" />}>\nText\n</Callout>\n',
    "<Tabs items={['a']} onChange={() => 1}>\n<Tabs.Tab>\nA\n</Tabs.Tab>\n</Tabs>\n",
    "<Tabs items={['a']}>\n<Tabs.Tab id=\"x\">\nA\n</Tabs.Tab>\n</Tabs>\n",
  ]) {
    const errors = mdx(source)
    assert.ok(errors.length >= 1, `accepted: ${source}`)
    assert.match(errors.join('\n'), /attribute/)
  }
})

test('mdx: an allowed attribute with a non-literal value is rejected', () => {
  for (const source of [
    '<Callout type={process.env.X}>\nText\n</Callout>\n',
    '<Callout type="banner">\nText\n</Callout>\n',
    '<Callout type>\nText\n</Callout>\n',
    "<Tabs items={globalThis.items}>\n<Tabs.Tab>\nA\n</Tabs.Tab>\n</Tabs>\n",
    "<Tabs items={['a', fetch('https://example.com')]}>\n<Tabs.Tab>\nA\n</Tabs.Tab>\n</Tabs>\n",
    "<Tabs items={['a', ...more]}>\n<Tabs.Tab>\nA\n</Tabs.Tab>\n</Tabs>\n",
    "<Tabs items={[`a${1}`]}>\n<Tabs.Tab>\nA\n</Tabs.Tab>\n</Tabs>\n",
    "<Tabs items=\"a\">\n<Tabs.Tab>\nA\n</Tabs.Tab>\n</Tabs>\n",
    "<Tabs items={['a']} defaultIndex={idx}>\n<Tabs.Tab>\nA\n</Tabs.Tab>\n</Tabs>\n",
  ]) {
    const errors = mdx(source)
    assert.ok(errors.length >= 1, `accepted: ${source}`)
  }
})
