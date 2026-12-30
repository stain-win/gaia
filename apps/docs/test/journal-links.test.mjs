// Nothing tracked may link to the journal, the untracked folder of working
// notes at the repository root that is deleted after its content moved to the
// site (DOCS-07). The fixture holds its file names without the folder, so the
// fixture does not match this search. `.planning/` is historical record and is
// exempt (D-08, ruling of 2026-12-28).
//
// No path into that folder may be written in this file as one string, or the
// file finds itself.
import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { lstat, readFile, readlink } from 'node:fs/promises'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(fileURLToPath(new URL('..', import.meta.url)), '..', '..')
const NAMES = (await readFile(new URL('./fixtures/journal-files.txt', import.meta.url), 'utf8')).split('\n').filter(Boolean)
const FOLDER = 'docs/'
const escape = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
// The folder's own name, not the end of a longer one and not `apps/docs`.
const LINK = new RegExp(`(?<![\\w-])(?<!apps/)${FOLDER}(?:${NAMES.map(escape).join('|')})(?!\\w)`)

// The numbers of the lines of `text` that name a journal file.
const linkLines = (text) => text.split('\n').flatMap((line, i) => (LINK.test(line) ? [i + 1] : []))

// The text of a tracked file; for a symlink, the path it points to. A file that
// is deleted but not yet staged has none.
async function content (file) {
  const full = path.join(REPO_ROOT, file)
  try {
    return (await lstat(full)).isSymbolicLink() ? await readlink(full) : await readFile(full, 'utf8')
  } catch (err) {
    if (err.code === 'ENOENT') return ''
    throw err
  }
}

test('the fixture holds the 100 journal file names, without a folder', () => {
  assert.equal(NAMES.length, 100)
  assert.equal(new Set(NAMES).size, 100)
  assert.deepEqual(NAMES.filter((name) => name.includes('/') || name !== name.trim()), [])
})

test('a journal path is found, and a path of apps/docs is not', () => {
  for (const name of NAMES) {
    const text = [
      `see ${FOLDER}${name} for details`,
      `see apps/${FOLDER}${name} for details`,
      `[notes](../${FOLDER}${name})`,
      `see my${FOLDER}${name} and ${name}`,
      `${FOLDER}${name}x`,
      `apps/${FOLDER}${name} and ${FOLDER}${name}.`
    ].join('\n')
    assert.deepEqual(linkLines(text), [1, 3, 6], name)
  }
})

test('no tracked file outside .planning/ names a journal file', async () => {
  const tracked = execFileSync('git', ['ls-files', '-z'], { cwd: REPO_ROOT, encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 })
    .split('\0')
    .filter((file) => file && !file.startsWith('.planning/'))
  assert.ok(tracked.includes('README.md'), 'git listed no repository files')

  // Only the place is reported: the line itself may hold journal text.
  const found = []
  for (const file of tracked) {
    for (const line of linkLines(await content(file))) found.push(`${file}:${line}`)
  }
  assert.deepEqual(found, [], `these lines name a journal file:\n${found.join('\n')}`)
})
