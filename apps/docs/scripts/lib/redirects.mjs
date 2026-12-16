// The one redirects parser (D-05, D-06) shared by check-urls.mjs, gen-caddyfile.mjs
// and verify-site.mjs.
//
// redirects.txt is repository text that becomes Caddy directives, so every value
// is validated as a literal same-site path before it can reach the generated
// Caddyfile: nothing a request carries (path, query, host, header) is ever part of
// a generated Location, and a value that passes here is safe to write into the
// Caddyfile verbatim as one token.

// One leading slash, a first character that is a lowercase letter or digit, then
// plain segment characters. No scheme (`:`), backslash, percent sign, `#`, `?`,
// quote, backtick, `$`, brace, `*`, `@`, whitespace or control character can match.
const PATH = /^\/[a-z0-9][a-z0-9._/-]*$/

// Reasons shown for the hostile forms people actually try, checked in order so
// the message names the first thing that is wrong.
const PROBLEMS = [
  [/^[a-z][a-z0-9+.-]*:/i, 'has a scheme (only same-site paths are allowed)'],
  [/^\/\//, 'starts with "//" (a protocol-relative URL leaves the site)'],
  [/^\/\\/, 'starts with "/\\" (a browser reads it as another host)'],
  [/\\/, 'contains a backslash'],
  [/%/, 'contains a percent sign'],
  [/[#?]/, 'contains "#" or "?"'],
  [/["'`]/, 'contains a quote or backtick'],
  [/\$/, 'contains "$"'],
  [/[{}]/, 'contains a placeholder brace'],
  [/\.\./, 'contains ".."'],
  [/\/\//, 'contains "//"'],
  [/(?:^|\/)\./, 'has a path segment that starts with a dot']
]

/** `/old` -> `/old.md`; the root `/` -> `/index.md`. The `.md` sibling of a page. */
export function twinOf(url) {
  return url === '/' ? '/index.md' : `${url}.md`
}

// Problem with one path value, or undefined. `role` is 'source' or 'target'.
function pathProblem(value, role) {
  if (role === 'target' && value === '/') return undefined
  for (const [pattern, message] of PROBLEMS) {
    if (pattern.test(value)) return message
  }
  if (!PATH.test(value)) {
    return 'must be a same-site path made of lowercase letters, digits, ".", "_", "-" and "/", starting with "/"'
  }
  if (value.endsWith('/')) return 'ends with "/" (the canonical form has no trailing slash)'
  if (value.endsWith('.md')) {
    return role === 'source'
      ? 'ends with ".md" (the .md twin is generated automatically)'
      : 'ends with ".md" (name the page, not its .md twin)'
  }
  return undefined
}

/**
 * Parse redirects.txt: one `<from> <to>` pair per line, `#` comments and blank
 * lines ignored. Returns `{ entries: [{ line, from, to }], errors }`; every
 * error string starts with `redirects.txt line <n>:` (1-based). A line with any
 * error contributes no entry.
 */
export function parseRedirects(text) {
  const entries = []
  const errors = []
  const sources = new Map()
  const lines = text.replace(/^﻿/, '').split('\n')
  lines.forEach((raw, index) => {
    const n = index + 1
    const fail = (message) => errors.push(`redirects.txt line ${n}: ${message}`)
    // CRLF files: drop the one `\r` that belongs to the line ending. Any other
    // `\r` is a smuggled line break and is rejected below.
    const line = raw.endsWith('\r') ? raw.slice(0, -1) : raw
    const stripped = line.replace(/^[ \t]+/, '')
    if (stripped === '' || stripped.startsWith('#')) return
    if (/[^\t\x20-\x7e]/.test(line)) {
      fail('contains a control, non-ASCII or line-break character (including a stray carriage return)')
      return
    }
    const fields = stripped.replace(/[ \t]+$/, '').split(/[ \t]+/)
    if (fields.length !== 2) {
      fail(`expected exactly two fields "<from> <to>", found ${fields.length}: ${JSON.stringify(stripped)}`)
      return
    }
    const [from, to] = fields
    const fromProblem = pathProblem(from, 'source')
    if (fromProblem) {
      fail(`source ${JSON.stringify(from)} ${fromProblem}`)
      return
    }
    const toProblem = pathProblem(to, 'target')
    if (toProblem) {
      fail(`target ${JSON.stringify(to)} ${toProblem}`)
      return
    }
    if (sources.has(from)) {
      fail(`source ${from} is already redirected on line ${sources.get(from)}`)
      return
    }
    sources.set(from, n)
    entries.push({ line: n, from, to })
  })
  return { entries, errors }
}

const DIRECTIVE = /^redir (\/[a-z0-9][a-z0-9._/-]*) (\/(?:[a-z0-9][a-z0-9._/-]*)?) permanent$/

/**
 * The Caddyfile lines for validated entries: the page redirect and its `.md`
 * twin, each `redir <from> <to> permanent`. Re-checks every line it builds, so a
 * caller that skipped parseRedirects cannot smuggle a token into the config.
 */
export function redirectDirectives(entries) {
  const lines = []
  for (const { from, to } of entries) {
    for (const [source, target] of [
      [from, to],
      [twinOf(from), twinOf(to)]
    ]) {
      const directive = `redir ${source} ${target} permanent`
      if (!DIRECTIVE.test(directive)) {
        throw new Error(`refusing to render an unsafe redirect directive: ${JSON.stringify(directive)}`)
      }
      lines.push(directive)
    }
  }
  return lines
}
