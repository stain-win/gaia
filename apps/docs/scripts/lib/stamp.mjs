// The build stamp: DOCS_VERSION and DOCS_COMMIT. One rule serves every place
// the stamp is written (`llms.txt`, `llms-full.txt` and the HTML footer), so the
// two surfaces can never accept different inputs.
//
// The version and commit end up in files that agents read and then act on, so
// they are limited to what a tag, a `git describe` string or a hash is made
// of: no whitespace, no markdown, no markup, no second line.
export const STAMP = /^[A-Za-z0-9][A-Za-z0-9._+-]{0,99}$/

/** Throw unless `value` is a well-formed stamp part; `name` is the variable named in the error. */
export function checkStamp(name, value) {
  if (typeof value !== 'string' || !STAMP.test(value)) {
    throw new Error(
      `${name} must be 1-100 characters of letters, digits, '.', '_', '+' or '-', got ${JSON.stringify(value)}`
    )
  }
}

/** The HTML footer text (D-17, UI-SPEC R5): the validated version and the first 7 characters of the commit. */
export function footerText(version, commit) {
  checkStamp('DOCS_VERSION', version)
  checkStamp('DOCS_COMMIT', commit)
  return `Gaia docs · ${version} (${commit.slice(0, 7)})`
}
