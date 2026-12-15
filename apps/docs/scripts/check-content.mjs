// Content gate (D-12): fail the build on raw HTML in any content file and on
// MDX components, expressions or imports outside the allowlist.
//
// In `.md`, `<name>` is parsed as a raw HTML tag and swallows its text on the
// rendered page; in `.mdx` it is a compile error. Placeholders belong in code
// spans or escaped (`\<name\>`).
import { readFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { unified } from 'unified'
import remarkParse from 'remark-parse'
import remarkMdx from 'remark-mdx'
import remarkFrontmatter from 'remark-frontmatter'
import { visit } from 'unist-util-visit'
import { listPages } from './lib/pages.mjs'

const ALLOW = new Set(['Callout', 'Tabs', 'Tabs.Tab'])
// Names that may be imported from 'nextra/components': the allowlisted
// components that exist as exports (`Tabs.Tab` is reached through `Tabs`).
const IMPORTABLE = new Set(['Callout', 'Tabs'])

const IMPORT_STATEMENT =
  /^[ \t]*import\s*\{([^}]*)\}\s*from\s*(['"])nextra\/components\2[ \t]*;?[ \t]*$/gm

/** Return error strings of the form `line <n>: <message>`; empty when clean. */
export function checkContent(source, { mdx }) {
  const proc = unified().use(remarkParse).use(remarkFrontmatter, ['yaml'])
  if (mdx) proc.use(remarkMdx)
  let tree
  try {
    tree = proc.parse(source)
  } catch (err) {
    const line = err.line ?? err.position?.start?.line ?? 1
    return [`line ${line}: cannot parse: ${err.reason ?? err.message}`]
  }

  const errors = []
  const at = (node) => node.position?.start?.line ?? 1
  visit(tree, (node) => {
    if (node.type === 'html') {
      errors.push(
        `line ${at(node)}: raw HTML ${JSON.stringify(node.value)} (put placeholders in code spans or escape them as \\<name\\>)`
      )
    }
    if (!mdx) return
    if (
      (node.type === 'mdxJsxFlowElement' || node.type === 'mdxJsxTextElement') &&
      !ALLOW.has(node.name)
    ) {
      errors.push(
        `line ${at(node)}: disallowed component <${node.name ?? ''}> (allowed: ${[...ALLOW].join(', ')})`
      )
    }
    if (node.type === 'mdxFlowExpression' || node.type === 'mdxTextExpression') {
      errors.push(`line ${at(node)}: expression {${node.value}} is not allowed`)
    }
    if (node.type === 'mdxjsEsm') {
      const remainder = node.value.replace(IMPORT_STATEMENT, (_, names) => {
        for (const raw of names.split(',')) {
          const name = raw.trim()
          if (name !== '' && !IMPORTABLE.has(name)) {
            errors.push(
              `line ${at(node)}: import of "${name}" is not allowed (allowed: ${[...IMPORTABLE].join(', ')})`
            )
          }
        }
        return ''
      })
      if (remainder.trim() !== '') {
        errors.push(
          `line ${at(node)}: only named imports from 'nextra/components' are allowed, got ${JSON.stringify(remainder.trim())}`
        )
      }
    }
  })
  return errors
}

async function main() {
  const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
  const pages = await listPages(appDir)
  let failed = false
  for (const page of pages) {
    // Read the whole file, not page.body, so reported lines match the file.
    const source = (await readFile(path.join(appDir, page.file), 'utf8')).replace(
      /\r\n?/g,
      '\n'
    )
    for (const error of checkContent(source, { mdx: page.mdx })) {
      const m = /^line (\d+): (.*)$/s.exec(error)
      console.error(m ? `${page.file}:${m[1]}: ${m[2]}` : `${page.file}: ${error}`)
      failed = true
    }
  }
  if (failed) process.exit(1)
  console.log(`content gate: ${pages.length} pages clean`)
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main().catch((err) => {
    console.error(err.message)
    process.exit(1)
  })
}
