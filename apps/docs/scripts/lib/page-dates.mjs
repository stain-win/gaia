// The "Last updated" date of every page, from git. Nextra 4.6.1 has such a date
// too, but it compiles all pages with one cached compiler that keeps the date of
// the page compiled first, so app/[[...mdxPath]]/page.jsx replaces it with these.
import { execFileSync } from 'node:child_process'
import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'

// The image build has no git history: `make docs-image` and `make docs-up` write
// the same log to this file first (Makefile, docs-page-dates).
export const LOG_FILE = 'page-dates.log'
export const LOG_ARGS = ['-c', 'core.quotepath=off', 'log', '--format=date %cs', '--name-only', '--relative', '--', 'content']

// Newest commit first, so the first date seen for a file is its last change.
// Noon UTC: the theme prints the reader's local day, which is then the day of
// the commit in nearly every time zone, and the same one the server rendered.
export function parseLog(log) {
  const dates = {}
  let date
  for (const line of log.split('\n')) {
    const day = /^date (\d{4}-\d{2}-\d{2})$/.exec(line)
    if (day) date = Date.parse(`${day[1]}T12:00:00Z`)
    else if (line && date) dates[line] ??= date
  }
  return dates
}

function gitLog(appDir) {
  const git = (args) =>
    execFileSync('git', args, { cwd: appDir, encoding: 'utf8', maxBuffer: 1 << 28, stdio: ['ignore', 'pipe', 'ignore'] })
  try {
    // A shallow clone would date every page to its oldest commit.
    if (git(['rev-parse', '--is-shallow-repository']).trim() !== 'false') return ''
    return git(LOG_ARGS)
  } catch {
    return ''
  }
}

// { 'content/quickstart.md': <ms> }. A page without a known date shows none.
export function pageDates(appDir) {
  const dates = parseLog(gitLog(appDir))
  const file = join(appDir, LOG_FILE)
  if (Object.keys(dates).length > 0 || !existsSync(file)) return dates
  return parseLog(readFileSync(file, 'utf8'))
}
