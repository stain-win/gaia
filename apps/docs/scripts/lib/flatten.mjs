// MDX -> flat markdown for the agent copy (D-12). Only the allowlisted
// components have a rendering; anything else that is JSX or an expression is a
// build error, so no JSX can reach an agent even if the content gate is
// bypassed.
//
//   <Callout type="warning">…</Callout>  ->  > **Warning:** …
//   <Tabs items={['A', 'B']}> … </Tabs>   ->  ### A / …  ### B / …
//   import … from 'nextra/components'     ->  (removed)
import { unified } from 'unified'
import remarkFrontmatter from 'remark-frontmatter'
import remarkGfm from 'remark-gfm'
import remarkMdx from 'remark-mdx'
import remarkParse from 'remark-parse'
import remarkStringify from 'remark-stringify'

// Same labels the Nextra theme shows as the Callout title; the content gate
// (scripts/check-content.mjs) allows exactly these types.
const CALLOUT_LABELS = {
  default: 'Note',
  info: 'Info',
  warning: 'Warning',
  error: 'Error',
  important: 'Important'
}

const textOf = (value) => ({ type: 'text', value })
const paragraph = (children) => ({ type: 'paragraph', children })

/**
 * Flatten one MDX source to plain markdown. Frontmatter and `mdxjsEsm` nodes
 * (the `nextra/components` import) are dropped; `file` only names the page in
 * error messages.
 */
export function flattenMdx(source, file) {
  const fail = (message) => {
    throw new Error(`${file}: ${message}`)
  }
  const line = (node) => node.position?.start?.line ?? '?'

  const tree = unified()
    .use(remarkParse)
    .use(remarkGfm)
    .use(remarkFrontmatter, ['yaml'])
    .use(remarkMdx)
    .parse(source)

  const isElement = (node, name) =>
    (node.type === 'mdxJsxFlowElement' || node.type === 'mdxJsxTextElement') && node.name === name

  // A component written on one line (`<Callout>text</Callout>`) parses as a
  // text element inside a paragraph, and consecutive such lines share one
  // paragraph. Return those elements when the paragraph holds nothing else, so
  // both spellings flatten the same way.
  function elementsOf(node) {
    if (node.type !== 'paragraph') return null
    const meaningful = node.children.filter((c) => !(c.type === 'text' && c.value.trim() === ''))
    return meaningful.length > 0 && meaningful.every((c) => c.type === 'mdxJsxTextElement')
      ? meaningful
      : null
  }

  // The flow children of an allowlisted element: a text element carries
  // phrasing content, which becomes one paragraph.
  const contentOf = (element) =>
    element.type === 'mdxJsxTextElement'
      ? [paragraph(convertChildren(element.children))]
      : convertChildren(element.children)

  function convertChildren(children) {
    return children.flatMap((child) => convertNode(child))
  }

  function convertNode(node) {
    switch (node.type) {
      case 'mdxjsEsm':
      case 'yaml':
        return []
      case 'mdxFlowExpression':
      case 'mdxTextExpression':
        return fail(`line ${line(node)}: expression {${node.value}} survived the content gate`)
      case 'mdxJsxFlowElement':
        return convertElement(node)
      case 'mdxJsxTextElement':
        return fail(`line ${line(node)}: inline <${node.name ?? ''}> cannot be flattened`)
      case 'paragraph': {
        const elements = elementsOf(node)
        if (elements) return elements.flatMap((element) => convertElement(element))
        break
      }
      default:
    }
    if (Array.isArray(node.children)) node.children = convertChildren(node.children)
    return [node]
  }

  function convertElement(node) {
    if (node.name === 'Callout') return [convertCallout(node)]
    if (node.name === 'Tabs') return convertTabs(node)
    return fail(
      `line ${line(node)}: <${node.name ?? ''}> is not an allowlisted component and cannot be flattened`
    )
  }

  function convertCallout(node) {
    let type = 'default'
    for (const attr of node.attributes) {
      if (attr.type !== 'mdxJsxAttribute' || attr.name !== 'type' || typeof attr.value !== 'string') {
        fail(`line ${line(node)}: <Callout> accepts only a string-literal type attribute`)
      }
      type = attr.value
    }
    if (!Object.hasOwn(CALLOUT_LABELS, type)) {
      fail(`line ${line(node)}: <Callout type="${type}"> is not one of ${Object.keys(CALLOUT_LABELS).join(', ')}`)
    }
    const label = { type: 'strong', children: [textOf(`${CALLOUT_LABELS[type]}:`)] }
    const body = contentOf(node)
    const [first, ...rest] = body
    const children =
      first?.type === 'paragraph'
        ? [paragraph([label, textOf(' '), ...first.children]), ...rest]
        : [paragraph([label]), ...body]
    return { type: 'blockquote', children }
  }

  function tabItems(node) {
    const attrs = node.attributes
    const items = attrs.find((a) => a.type === 'mdxJsxAttribute' && a.name === 'items')
    // defaultIndex only picks the tab shown first in the browser; the flat copy
    // lists every tab, so it is accepted (the content gate validates it) and dropped.
    const stray = attrs.filter((a) => a !== items && !(a.type === 'mdxJsxAttribute' && a.name === 'defaultIndex'))
    if (stray.length > 0) fail(`line ${line(node)}: <Tabs> accepts only items and defaultIndex here`)
    const body = items?.value?.data?.estree?.body
    const expr = body?.length === 1 && body[0].type === 'ExpressionStatement' ? body[0].expression : null
    if (
      expr?.type !== 'ArrayExpression' ||
      !expr.elements.every((el) => el?.type === 'Literal' && typeof el.value === 'string')
    ) {
      fail(`line ${line(node)}: <Tabs items> must be an array of string literals`)
    }
    return expr.elements.map((el) => el.value)
  }

  function convertTabs(node) {
    const items = tabItems(node)
    const tabs = []
    for (const child of node.children) {
      const found = isElement(child, 'Tabs.Tab') ? [child] : elementsOf(child)
      if (!found || !found.every((el) => el.name === 'Tabs.Tab')) {
        fail(`line ${line(child)}: <Tabs> may contain only <Tabs.Tab> elements`)
      }
      for (const element of found) {
        if (element.attributes.length > 0) {
          fail(`line ${line(element)}: <Tabs.Tab> takes no attributes`)
        }
        tabs.push(element)
      }
    }
    if (tabs.length !== items.length) {
      fail(`line ${line(node)}: <Tabs> has ${items.length} items but ${tabs.length} <Tabs.Tab> elements`)
    }
    return tabs.flatMap((tab, i) => [
      { type: 'heading', depth: 3, children: [textOf(items[i])] },
      ...contentOf(tab)
    ])
  }

  tree.children = convertChildren(tree.children)

  return unified()
    .use(remarkGfm)
    .use(remarkStringify, { bullet: '-', fence: '`', fences: true, rule: '-', listItemIndent: 'one' })
    .stringify(tree)
}
