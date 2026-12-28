// What a language skill may hold (D-18, D-22). Every fenced block whose language
// is not `sh` or `text` is a code listing: its fence line names the file, as in
// ```go file=examples/go-service/main.go
// and its lines must be consecutive lines of that file, so a listing cannot
// drift from the code CI runs. The steps the base skill owns (registration,
// policy, the certificate mount) must not appear.
//
// The mark sits on the fence line because the content gate forbids HTML comments.
import { readFile } from 'node:fs/promises'
import path from 'node:path'
import { unified } from 'unified'
import remarkParse from 'remark-parse'
import remarkGfm from 'remark-gfm'

const NOT_LISTINGS = ['sh', 'text']
const MARK = /^file=(\S+)$/

/** Every code of the page: fenced blocks and inline spans, in source order. */
function codeNodes(markdown) {
  const out = []
  const walk = (node) => {
    if (node.type === 'code' || node.type === 'inlineCode') {
      out.push({
        fenced: node.type === 'code',
        line: node.position.start.line,
        lang: node.lang ?? '',
        meta: node.meta ?? '',
        code: node.value
      })
    }
    for (const child of node.children ?? []) walk(child)
  }
  walk(unified().use(remarkParse).use(remarkGfm).parse(markdown))
  return out
}

/** The fenced blocks of a skill that must be excerpts of its example. */
export const listingsOf = (markdown) => codeNodes(markdown).filter((n) => n.fenced && !NOT_LISTINGS.includes(n.lang))

// `lines` without the leading white space that all non-blank lines share; a line
// of white space only becomes empty.
function dedent(lines) {
  let indent
  for (const line of lines) {
    if (line.trim() === '') continue
    const own = /^[ \t]*/.exec(line)[0]
    if (indent === undefined) indent = own
    while (!own.startsWith(indent)) indent = indent.slice(0, -1)
  }
  return lines.map((line) => (line.trim() === '' ? '' : line.slice(indent?.length ?? 0)))
}

function isExcerpt(listing, file) {
  const wanted = dedent(listing.split('\n'))
  const lines = file.split('\n')
  const joined = wanted.join('\n')
  for (let i = 0; i + wanted.length <= lines.length; i++) {
    if (dedent(lines.slice(i, i + wanted.length)).join('\n') === joined) return true
  }
  return false
}

/**
 * One problem per listing that is not an excerpt of a file of the example.
 *
 * @param {string} markdown  the skill
 * @param {{name: string, example: string, repoRoot: string}} skill  `example` is
 *        the skill's folder, relative to `repoRoot`, such as examples/go-service
 * @returns {Promise<string[]>}
 */
export async function excerptProblems(markdown, { name, example, repoRoot }) {
  const problems = []
  for (const { line, meta, code } of listingsOf(markdown)) {
    const where = `${name}:${line}`
    const file = MARK.exec(meta)?.[1]
    if (!file) {
      problems.push(`${where}: a listing has no file= mark; every block that is not sh or text names the file it is from`)
    } else if (path.posix.normalize(file) !== file || !file.startsWith(`${example}/`)) {
      problems.push(`${where}: ${file} must be a file under ${example}/`)
    } else if (code.trim() === '') {
      problems.push(`${where}: the listing of ${file} is empty`)
    } else {
      let text
      try {
        text = await readFile(path.join(repoRoot, file), 'utf8')
      } catch (err) {
        if (err.code !== 'ENOENT') throw err
        problems.push(`${where}: ${file} does not exist`)
        continue
      }
      if (!isExcerpt(code, text)) {
        problems.push(`${where}: the listing is not consecutive lines of ${file}; copy them again from the file`)
      }
    }
  }
  return problems
}

// The base skill's steps, by what only they contain. A command counts in a shell
// block or an inline span, not in a listing: the example's own error messages
// name `gaia clients register`.
const BASE_STEPS = [
  ['registration', /\b(clients\s+(register\s+[a-z<-]|revoke\b)|secrets\s+import\b)/],
  ['a policy', /\bpolicy\s+set\b|"(rules|capabilities)"\s*:/],
  ['the certificate volume', /\bstate\/creds\b|^\s*volumes:|cat\s*>\s*compose\./m]
]

/**
 * Everything wrong with a language skill: its listings, the base skill's steps it
 * repeats, and a missing command block or listing.
 *
 * @returns {Promise<string[]>}
 */
export async function languageSkillProblems(markdown, skill) {
  const problems = await excerptProblems(markdown, skill)
  const nodes = codeNodes(markdown)
  if (!nodes.some((n) => n.fenced && n.lang === 'sh')) problems.push(`${skill.name}: the skill has no command block`)
  if (listingsOf(markdown).length === 0) problems.push(`${skill.name}: the skill has no code listing`)
  for (const node of nodes) {
    if (node.fenced && !NOT_LISTINGS.includes(node.lang)) continue
    const code = node.code.replace(/\\\n\s*/g, ' ')
    for (const [step, pattern] of BASE_STEPS) {
      if (pattern.test(code)) problems.push(`${skill.name}:${node.line}: repeats ${step}, which is the base skill's step`)
    }
  }
  return problems
}
