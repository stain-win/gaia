import assert from 'node:assert/strict'
import { test } from 'node:test'
import remarkGfm from 'remark-gfm'
import remarkParse from 'remark-parse'
import { unified } from 'unified'
import { visit } from 'unist-util-visit'
import { remarkRowAnchors } from '../scripts/lib/row-anchors.mjs'

// The id of every table row after the plugin ran, undefined for a row without.
function rowIds(markdown) {
  const tree = unified().use(remarkParse).use(remarkGfm).parse(markdown)
  remarkRowAnchors()(tree)
  const ids = []
  visit(tree, 'tableRow', (row) => ids.push(row.data?.hProperties?.id))
  return ids
}

const table = (...cells) =>
  ['| Message | Fix |', '| --- | --- |', ...cells.map((cell) => `| ${cell} | x |`), ''].join('\n')

test('a row gets the id of the self-link that ends its first cell', () => {
  assert.deepEqual(
    rowIds(table('`daemon is locked` [daemon-locked](#daemon-locked)', '`a \\| b` [a-b](#a-b)')),
    [undefined, 'daemon-locked', 'a-b']
  )
})

test('other tables are left alone', () => {
  const rows = [
    // A link to another page, and a link to a heading under another name.
    '[`doctor`](/reference/cli/doctor)',
    '[Run the checks](#run-the-checks)',
    // The self-link does not end the cell.
    '[daemon-locked](#daemon-locked) is the row',
    // Not a usable id.
    '[Daemon](#Daemon)',
    // A code span is not the plain text of a self-link.
    '[`listen-addr`](#listen-addr)',
    'plain',
  ]
  assert.deepEqual(rowIds(table(...rows)), Array(rows.length + 1).fill(undefined))
})
