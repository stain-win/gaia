// A table row with an address of its own (D-15): when the first cell of a row
// ends with a link to itself, `[daemon-locked](#daemon-locked)`, the row gets
// that id, so /troubleshooting/errors#daemon-locked lands on it. Only a link
// whose text is its own fragment counts, so no other table is touched.
import { visit } from 'unist-util-visit'

const ROW_ID = /^[a-z0-9-]+$/

export function remarkRowAnchors() {
  return (tree) => {
    visit(tree, 'tableRow', (row) => {
      const link = row.children[0]?.children.at(-1)
      if (link?.type !== 'link' || !link.url.startsWith('#')) return
      const id = link.url.slice(1)
      const [text, ...rest] = link.children
      if (!ROW_ID.test(id) || rest.length > 0 || text?.type !== 'text' || text.value !== id) return
      row.data = { ...row.data, hProperties: { ...row.data?.hProperties, id } }
    })
  }
}
