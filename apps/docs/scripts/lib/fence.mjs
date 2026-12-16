// Fenced-code-block balance check, shared by the served-site check
// (verify-site.mjs). A closing fence is a line of the same character, at least
// as long as the opener, with nothing after it (CommonMark).
export function hasUnclosedFence(md) {
  let open = null // { ch, len }
  for (const line of md.split('\n')) {
    const m = /^ {0,3}(`{3,}|~{3,})(.*)$/.exec(line)
    if (!m) continue
    const fence = m[1]
    if (!open) {
      open = { ch: fence[0], len: fence.length }
      continue
    }
    if (fence[0] === open.ch && fence.length >= open.len && m[2].trim() === '') open = null
  }
  return open !== null
}
