// UI-SPEC R7: in the flat `.md` copies, links to other pages of the site become
// absolute `<host><path>.md` URLs, so an agent that follows one without an
// `Accept: text/markdown` header still gets markdown. The HTML pages keep
// their root-relative links.
//
// The markdown is parsed only to find link destinations; each change is a
// splice of the original string at the destination's offsets, never a
// re-stringify, so tables, escapes and every other byte stay as written.
import { unified } from 'unified'
import remarkGfm from 'remark-gfm'
import remarkParse from 'remark-parse'
import { visit } from 'unist-util-visit'

// `/reference/cli/doctor#flags` -> { path: '/reference/cli/doctor', suffix: '#flags' }
function splitDestination(url) {
  const cut = url.search(/[#?]/)
  return cut === -1 ? { path: url, suffix: '' } : { path: url.slice(0, cut), suffix: url.slice(cut) }
}

// Offset of the destination text of a `link` node, or -1 when the source does
// not look the way the node says (escapes, an angle-bracket destination, ...).
function linkDestinationOffset(source, node) {
  const last = node.children.at(-1)
  const afterText = last ? last.position.end.offset : node.position.start.offset + 1
  if (source.slice(afterText, afterText + 2) !== '](') return -1
  return skipSpace(source, afterText + 2)
}

// Offset of the destination text of a `definition` node: `[label]: <dest>`.
function definitionDestinationOffset(source, node) {
  const start = node.position.start.offset
  const colon = source.indexOf(']:', start)
  if (colon === -1 || colon >= node.position.end.offset) return -1
  return skipSpace(source, colon + 2)
}

function skipSpace(source, from) {
  let i = from
  while (source[i] === ' ' || source[i] === '\t' || source[i] === '\n') i++
  return i
}

/**
 * Rewrite page links in `markdown`. `pageUrls` is the Set of page URLs from
 * `listPages`; `host` the `docsHost()` value.
 */
export function rewriteMdLinks(markdown, { host, pageUrls }) {
  const tree = unified().use(remarkParse).use(remarkGfm).parse(markdown)
  const edits = []
  visit(tree, (node) => {
    if (node.type !== 'link' && node.type !== 'definition') return
    const url = node.url
    if (typeof url !== 'string' || !url.startsWith('/') || url.startsWith('//')) return
    const { path, suffix } = splitDestination(url)
    if (!pageUrls.has(path)) return
    const at =
      node.type === 'link'
        ? linkDestinationOffset(markdown, node)
        : definitionDestinationOffset(markdown, node)
    if (at === -1 || !markdown.startsWith(url, at)) return
    const target = path === '/' ? `${host}/index.md` : `${host}${path}.md`
    edits.push({ at, length: url.length, text: `${target}${suffix}` })
  })

  let out = markdown
  for (const edit of edits.sort((a, b) => b.at - a.at)) {
    out = out.slice(0, edit.at) + edit.text + out.slice(edit.at + edit.length)
  }
  return out
}
