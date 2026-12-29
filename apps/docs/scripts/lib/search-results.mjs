// What the search box lists (D-15): the order of the groups, the empty state and
// the failure state. A group has the shape of a Pagefind page, so the theme's
// search box draws it like any result. Pure, so Node tests cover every state.

export const ERRORS_PAGE = '/troubleshooting/errors'
export const LIMIT_MS = 10_000

const HTML = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }
// The theme renders a title as a text node and an excerpt as HTML. So every
// synthetic excerpt goes through here, and no title does.
const escapeHtml = (text) => text.replace(/[&<>"']/g, (c) => HTML[c])

// A query with nothing to look for: whitespace, the frame of a pasted terminal
// box, or characters that take no room.
const isBlank = (query) => query.replace(/[\u2500-\u257f\s\u200b\u2060]/g, '') === ''

// A group of synthetic options. Every address has a `#` part, the group's own
// too, and is used once.
const group = (name, title, options) => ({
  url: `${ERRORS_PAGE}#${name}`,
  meta: { title },
  sub_results: options.map(({ url, title, excerpt }) => ({ url, title, excerpt: escapeHtml(excerpt) })),
})

// The rows of the error table that a pasted text holds, at most three, in the
// order the matcher gave them.
export function matchGroup(hits) {
  const rows = hits.slice(0, 3)
  return group('matching-errors', rows.length === 1 ? 'Matching error' : 'Matching errors', rows.map((entry) => ({
    url: `${ERRORS_PAGE}#${entry.id}`,
    title: entry.message,
    excerpt: `Printed by ${entry.surfaces.join(', ')}. ${entry.cause}`,
  })))
}

// The one way on when there is nothing to show: the whole table.
const stateGroup = (name, title, excerpt) =>
  group(name, title, [{ url: `${ERRORS_PAGE}#all-errors`, title: 'Open the error table', excerpt }])

const noResults = () =>
  stateGroup('no-results', 'No page matches this search', 'Try only the error message, or browse the table.')

const unavailable = () =>
  stateGroup('search-unavailable', 'Search unavailable', 'Full-text search did not load. Reload the page, or browse the table.')

const pathOf = (url) => url.split('#')[0].replace(/\.html$/, '')
const under = (path, root) => path === root || path.startsWith(`${root}/`)

// Troubleshooting pages first, Contributing pages last.
function rank(page) {
  const path = pathOf(page.url)
  if (under(path, '/troubleshooting')) return 0
  return under(path, '/contributing') ? 2 : 1
}

// The full list for pages the index found. Sorting is stable, so the index's own
// order holds inside each rank.
function answer(hits, pages) {
  // With a match, the error page would only repeat the rows listed above it.
  const rest = pages.filter((page) => hits.length === 0 || pathOf(page.url) !== ERRORS_PAGE)
  rest.sort((a, b) => rank(a) - rank(b))
  if (hits.length > 0) return [matchGroup(hits), ...rest]
  return rest.length > 0 ? rest : [noResults()]
}

const failure = (hits) => (hits.length > 0 ? [matchGroup(hits), unavailable()] : [unavailable()])

// `promise`, or a rejection when it has not settled in `ms`.
function withLimit(promise, ms) {
  let timer
  const limit = new Promise((_, reject) => {
    timer = setTimeout(() => reject(new Error(`search gave no answer in ${ms} ms`)), ms)
  })
  return Promise.race([promise, limit]).finally(() => clearTimeout(timer))
}

// The lists for one query. `hits` are the matching rows of the error table;
// `search` asks the full-text index for its pages, and resolves to null when a
// newer query has replaced this one.
//
// `now` is what can be shown before the index answers, or null. `later` resolves
// to the full list, or to null when there is nothing to add to `now`.
export function resultLists(query, hits, search) {
  if (isBlank(query)) return { now: [], later: Promise.resolve(null) }
  const later = withLimit(new Promise((resolve) => resolve(search())), LIMIT_MS).then(
    (pages) => (pages === null ? null : answer(hits, pages)),
    (error) => {
      console.error('full-text search failed', error)
      return failure(hits)
    }
  )
  return { now: hits.length > 0 ? [matchGroup(hits)] : null, later }
}
