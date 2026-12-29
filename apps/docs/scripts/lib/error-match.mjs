// Which rows of the error table a pasted text holds (D-15). The full-text index
// cannot answer this: a paste carries paths, names and wrapper text that are on
// no single page. Pure, so Node tests cover it and the search box uses it.

export const ERRORS_PAGE = '/troubleshooting/errors'

// A template is compared by its literal text. Below this many characters it
// would match too much, so it matches nothing.
const MIN_LITERAL = 8
const MAX_MATCHES = 3
const SLOT = /<[^<>]+>/

// Lower case, without box-drawing characters and whitespace: a paste from a
// terminal breaks a message across lines and frames, and the one-line search box
// may keep or drop the line breaks.
const squash = (text) => text.toLowerCase().replace(/[\u2500-\u257f\s]/g, '')

// The number of literal characters of `message` found in order in `query`, or 0
// when one of its literal parts is missing.
function literalMatch(query, message) {
  let from = 0
  let length = 0
  for (const part of squash(message).split(SLOT)) {
    const at = query.indexOf(part, from)
    if (at < 0) return 0
    from = at + part.length
    length += part.length
  }
  return length
}

// The entries whose message the query holds, longest literal match first.
export function matchErrors(query, entries) {
  const squashed = squash(query)
  return entries
    .map((entry) => ({ entry, length: literalMatch(squashed, entry.message) }))
    .filter(({ length }) => length >= MIN_LITERAL)
    .sort((a, b) => b.length - a.length)
    .slice(0, MAX_MATCHES)
    .map(({ entry }) => entry)
}

const HTML = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }
const escapeHtml = (text) => text.replace(/[&<>"']/g, (c) => HTML[c])

// The matching errors as one result group of the theme's search box. The theme
// renders a title as a text node and an excerpt as HTML, so the excerpt is
// escaped here and the title must not be. Every address has a `#` part and is
// used once.
export function matchGroup(hits) {
  return {
    url: `${ERRORS_PAGE}#matching-errors`,
    meta: { title: hits.length === 1 ? 'Matching error' : 'Matching errors' },
    sub_results: hits.map((entry) => ({
      url: `${ERRORS_PAGE}#${entry.id}`,
      title: entry.message,
      excerpt: escapeHtml(`Printed by ${entry.surfaces.join(', ')}. ${entry.cause}`),
    })),
  }
}
