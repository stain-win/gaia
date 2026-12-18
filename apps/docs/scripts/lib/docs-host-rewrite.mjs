// Stub for the RED step: the exports exist so the tests load and fail on their
// assertions. The real rewrite replaces this in the GREEN commit.
export function rewriteDefaultHost(text) {
  return text
}

export function remarkDocsHost() {
  return () => {}
}
