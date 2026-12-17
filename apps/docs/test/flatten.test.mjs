import assert from 'node:assert/strict'
import { test } from 'node:test'
import { unified } from 'unified'
import remarkParse from 'remark-parse'
import remarkMdx from 'remark-mdx'
import { visit } from 'unist-util-visit'
import { flattenMdx } from '../scripts/lib/flatten.mjs'

const FILE = 'content/fixture.mdx'

test('Callout with a type becomes a blockquote opening with a bold label', () => {
  const out = flattenMdx('<Callout type="warning">Do X</Callout>\n', FILE)
  assert.equal(out, '> **Warning:** Do X\n')
})

test('Callout without a type is a Note', () => {
  assert.equal(flattenMdx('<Callout>Do X</Callout>\n', FILE), '> **Note:** Do X\n')
})

test('every allowed Callout type has its label', () => {
  const labels = {
    default: 'Note',
    info: 'Info',
    warning: 'Warning',
    error: 'Error',
    important: 'Important'
  }
  for (const [type, label] of Object.entries(labels)) {
    assert.equal(
      flattenMdx(`<Callout type="${type}">Body</Callout>\n`, FILE),
      `> **${label}:** Body\n`,
      type
    )
  }
})

test('a Callout type outside the allowed set throws naming the file', () => {
  assert.throws(
    () => flattenMdx('<Callout type="danger">Body</Callout>\n', FILE),
    (err) => err.message.includes(FILE)
  )
})

test('a multi-paragraph Callout keeps every paragraph inside the blockquote', () => {
  const out = flattenMdx('<Callout type="info">\nFirst paragraph.\n\nSecond paragraph.\n</Callout>\n', FILE)
  assert.equal(out, '> **Info:** First paragraph.\n>\n> Second paragraph.\n')
})

test('Tabs become one ### section per tab, in order, with fenced code kept byte for byte', () => {
  const source = [
    "<Tabs items={['npm', 'pnpm']}>",
    '  <Tabs.Tab>',
    'Install with npm.',
    '',
    '```sh',
    'npm   install  --save  gaia',
    '```',
    '  </Tabs.Tab>',
    '  <Tabs.Tab>',
    'Install with pnpm.',
    '  </Tabs.Tab>',
    '</Tabs>',
    ''
  ].join('\n')
  const out = flattenMdx(source, FILE)
  assert.equal(
    out,
    [
      '### npm',
      '',
      'Install with npm.',
      '',
      '```sh',
      'npm   install  --save  gaia',
      '```',
      '',
      '### pnpm',
      '',
      'Install with pnpm.',
      ''
    ].join('\n')
  )
})

test('a Tabs.Tab written on one line still becomes its section', () => {
  const source = "<Tabs items={['A', 'B']}>\n  <Tabs.Tab>one</Tabs.Tab>\n  <Tabs.Tab>two</Tabs.Tab>\n</Tabs>\n"
  assert.equal(flattenMdx(source, FILE), '### A\n\none\n\n### B\n\ntwo\n')
})

test('an item count that differs from the tab count throws naming the file', () => {
  const source = "<Tabs items={['A', 'B', 'C']}>\n  <Tabs.Tab>one</Tabs.Tab>\n  <Tabs.Tab>two</Tabs.Tab>\n</Tabs>\n"
  assert.throws(() => flattenMdx(source, FILE), (err) => err.message.includes(FILE))
})

test('an items element that is not a string literal throws naming the file', () => {
  const source = "<Tabs items={['A', name]}>\n  <Tabs.Tab>one</Tabs.Tab>\n  <Tabs.Tab>two</Tabs.Tab>\n</Tabs>\n"
  assert.throws(() => flattenMdx(source, FILE), (err) => err.message.includes(FILE))
})

test('the nextra/components import disappears', () => {
  const source = "import { Callout, Tabs } from 'nextra/components'\n\n# Title\n\n<Callout>Hi</Callout>\n"
  const out = flattenMdx(source, FILE)
  assert.ok(!out.includes('import'), out)
  assert.ok(!out.includes('nextra'), out)
  assert.equal(out, '# Title\n\n> **Note:** Hi\n')
})

test('plain markdown around the components is kept: headings, links, tables', () => {
  const source = [
    '# Title',
    '',
    'See the [CLI reference](/reference/cli) and `gaia doctor`.',
    '',
    '| A | B |',
    '| - | - |',
    '| 1 | 2 |',
    '',
    '<Callout type="info">Note</Callout>',
    ''
  ].join('\n')
  const out = flattenMdx(source, FILE)
  assert.ok(out.startsWith('# Title\n\nSee the [CLI reference](/reference/cli) and `gaia doctor`.\n'), out)
  assert.match(out, /\| A\s+\| B\s+\|/)
  assert.ok(out.endsWith('> **Info:** Note\n'), out)
})

test('a JSX element outside the allowlist throws naming the file', () => {
  assert.throws(() => flattenMdx('<div>raw</div>\n', FILE), (err) => err.message.includes(FILE))
  assert.throws(() => flattenMdx('Some <b>bold</b> text.\n', FILE), (err) => err.message.includes(FILE))
})

test('an expression throws naming the file', () => {
  assert.throws(() => flattenMdx('{1 + 1}\n', FILE), (err) => err.message.includes(FILE))
  assert.throws(() => flattenMdx('Total: {count}\n', FILE), (err) => err.message.includes(FILE))
})

test('the output holds no JSX node when re-parsed as MDX', () => {
  const source = [
    "import { Callout, Tabs } from 'nextra/components'",
    '',
    '# Page',
    '',
    '<Callout type="warning">',
    'Careful.',
    '',
    'Really.',
    '</Callout>',
    '',
    "<Tabs items={['Browser', 'Agent']}>",
    '  <Tabs.Tab>',
    'Use the sidebar.',
    '  </Tabs.Tab>',
    '  <Tabs.Tab>',
    'Fetch `/llms.txt`.',
    '  </Tabs.Tab>',
    '</Tabs>',
    ''
  ].join('\n')
  const out = flattenMdx(source, FILE)
  const tree = unified().use(remarkParse).use(remarkMdx).parse(out)
  const found = []
  visit(tree, (node) => {
    if (/^mdx/.test(node.type)) found.push(node.type)
  })
  assert.deepEqual(found, [])
})

test('Tabs defaultIndex, which the content gate allows, is accepted and dropped', () => {
  const source = "<Tabs items={['A', 'B']} defaultIndex=\"1\">\n<Tabs.Tab>\none\n</Tabs.Tab>\n<Tabs.Tab>\ntwo\n</Tabs.Tab>\n</Tabs>\n"
  assert.equal(flattenMdx(source, FILE), '### A\n\none\n\n### B\n\ntwo\n')
})
