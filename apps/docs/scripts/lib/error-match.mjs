// Which rows of the error table a pasted text holds (D-15). The full-text index
// cannot answer this: a paste carries paths, names and wrapper text that are on
// no single page. Pure, so Node tests cover it and the search box uses it.

// A template is compared by its literal text. Below this many characters it
// would match too much, so it matches nothing.
const MIN_LITERAL = 8
const MAX_MATCHES = 3
const SLOT = /<[^<>]+>/

// Without box-drawing characters and whitespace: a paste from a terminal breaks
// a message across lines and frames, and the one-line search box may keep or
// drop the line breaks.
const compact = (text) => text.replace(/[\u2500-\u257f\s]/g, '')
const squash = (text) => compact(text).toLowerCase()

// What a program prints right before the message of the error itself: a gRPC
// error as Go, Rust and JavaScript write it, and a failed check of gaia doctor.
// A wrapper around that message is often longer than the message.
const STATUS =
  'cancelled|unknown|invalid_argument|deadline_exceeded|not_found|already_exists|permission_denied|resource_exhausted|failed_precondition|aborted|out_of_range|unimplemented|internal|unavailable|data_loss|unauthenticated'
const CHECK = 'daemon\\.reachable|database\\.unlocked|cert\\.valid|cert\\.permissions|policy\\.access'
const MARKER = new RegExp(`(desc=|message:"|\\d(${STATUS}):|\\[fail\\](${CHECK}))$`)

// The number of literal characters of `message` found in order in `query`, or 0
// when one of its literal parts is missing.
function literalMatch(query, message) {
  let from = 0
  let length = 0
  for (const part of message.split(SLOT)) {
    const at = query.indexOf(part, from)
    if (at < 0) return 0
    from = at + part.length
    length += part.length
  }
  return length
}

// Whether an error marker stands right before the message anywhere in `query`.
function introduced(query, message) {
  const head = message.split(SLOT)[0]
  if (!head) return false
  for (let at = query.indexOf(head); at >= 0; at = query.indexOf(head, at + 1)) {
    if (MARKER.test(query.slice(0, at))) return true
  }
  return false
}

// The entries whose message the query holds: the message an error marker
// introduces first, then the longest literal match, then the one whose case is
// the pasted one.
export function matchErrors(query, entries) {
  const squashed = squash(query)
  const cased = compact(query)
  return entries
    .map((entry) => {
      const message = squash(entry.message)
      return {
        entry,
        length: literalMatch(squashed, message),
        marked: introduced(squashed, message),
        exact: literalMatch(cased, compact(entry.message)) > 0,
      }
    })
    .filter(({ length }) => length >= MIN_LITERAL)
    .sort((a, b) => b.marked - a.marked || b.length - a.length || b.exact - a.exact)
    .slice(0, MAX_MATCHES)
    .map(({ entry }) => entry)
}
