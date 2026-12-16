// Text transforms that apply only to the flat `.md` copies served to agents.

// Characters the reference generator backslash-escapes in prose (EscapeInline
// in apps/gaia/internal/docgen/docgen.go), minus `|`: an escaped pipe is what
// keeps a table cell in one piece, so it stays escaped.
const UNESCAPABLE = new Set(['\\', '`', '*', '_', '[', ']', '<', '>', '{', '}', '&'])

// unescapeProse removes markdown backslash escapes from prose so that an agent
// reading the raw file sees `FAILED_PRECONDITION` and `<owner>/<namespace>`,
// the text it has to type, not `FAILED\_PRECONDITION`. The site's HTML is
// built from the escaped source and is unaffected.
//
// Left exactly as written:
//   - fenced code blocks and inline code spans;
//   - `\|`;
//   - an escape that is the first thing on a line (after indentation, `>` and
//     list markers), where removing it could turn the line into a heading,
//     bullet, quote or link definition;
//   - a backslash before any other character.
//
// The result is meant to be read as text. Fed back through a markdown
// renderer, an unescaped `*` or `<` could be read as emphasis or a tag.
export function unescapeProse(body) {
  let fence = null
  return body
    .split('\n')
    .map((line) => {
      const f = /^ {0,3}(`{3,}|~{3,})/.exec(line)
      if (f) {
        if (fence === null) fence = { ch: f[1][0], len: f[1].length }
        else if (f[1][0] === fence.ch && f[1].length >= fence.len) fence = null
        return line
      }
      return fence === null ? unescapeLine(line) : line
    })
    .join('\n')
}

function unescapeLine(line) {
  const start = /^(?:[ \t]|>|[-+*][ \t]|\d+[.)][ \t])*/.exec(line)[0].length
  let out = line.slice(0, start)
  let i = start
  while (i < line.length) {
    const c = line[i]
    if (c === '`') {
      let n = 1
      while (line[i + n] === '`') n++
      const close = closingRun(line, i + n, n)
      if (close === -1) {
        out += line.slice(i, i + n)
        i += n
      } else {
        out += line.slice(i, close + n)
        i = close + n
      }
      continue
    }
    if (c === '\\' && i + 1 < line.length) {
      const next = line[i + 1]
      if (UNESCAPABLE.has(next) && i !== start) {
        out += next
        i += 2
        continue
      }
      out += c + next
      i += 2
      continue
    }
    out += c
    i++
  }
  return out
}

// Index of the next run of exactly n backticks at or after `from`, or -1.
function closingRun(line, from, n) {
  let i = from
  while (i < line.length) {
    if (line[i] !== '`') {
      i++
      continue
    }
    let m = 1
    while (line[i + m] === '`') m++
    if (m === n) return i
    i += m
  }
  return -1
}
