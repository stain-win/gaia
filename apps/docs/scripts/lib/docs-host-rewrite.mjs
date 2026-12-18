// One docs-host value in every build output (D-22).
//
// The content and the shipped skill name the default docs host (the literal in
// generated/site.json). A build for another host (DOCS_HOST, for example the
// harness serving the docs at a local address) must not leak the default one:
// an agent that follows a surviving link lands on the public site, or nowhere.
//
// rewriteDefaultHost rewrites text (the `.md` siblings, llms-full.txt and the
// raw skill); remarkDocsHost rewrites the same origin in the MDX tree, so the
// HTML pages carry the build host too.
import { visit } from 'unist-util-visit'

// What may follow the origin for it to be that origin and not the start of
// another one: a path, the end of the text, whitespace, a closing bracket or
// quote, a list separator, or sentence punctuation that ends the sentence. A
// `.` or `:` directly followed by more host or a port (`.evil.test`, `:8443`)
// and userinfo (`@`) are not in the set, so a lookalike host is never touched.
const AFTER_ORIGIN = '(?=[/\\s)\\]>"\'`,;]|[.:](?:\\s|$)|$)'

/**
 * Replace every `from` origin in `text` with `to`. The origin matches only as a
 * whole: followed by `/`, the end, whitespace, `)`, `]`, `>`, a quote, a comma
 * or semicolon, or a full stop or colon that ends a sentence. The identity when
 * `from` equals `to` (or is empty).
 */
export function rewriteDefaultHost(text, { from, to }) {
  if (!from || from === to) return text
  const escaped = from.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  return text.replace(new RegExp(escaped + AFTER_ORIGIN, 'g'), () => to)
}

/**
 * remark plugin: rewrite `from` to `to` in link and definition URLs, code and
 * inline code values and text nodes of the tree it is given. It also rewrites
 * the source text of the file (nextra embeds it in the page as `sourceCode`).
 */
export function remarkDocsHost({ from, to }) {
  const rewrite = (value) => rewriteDefaultHost(value, { from, to })
  return (tree, file) => {
    if (file && typeof file.value === 'string') file.value = rewrite(file.value)
    visit(tree, (node) => {
      if ((node.type === 'link' || node.type === 'definition') && typeof node.url === 'string') {
        node.url = rewrite(node.url)
      } else if (
        (node.type === 'code' || node.type === 'inlineCode' || node.type === 'text') &&
        typeof node.value === 'string'
      ) {
        node.value = rewrite(node.value)
      }
    })
  }
}
