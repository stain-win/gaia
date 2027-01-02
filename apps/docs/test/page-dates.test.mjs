import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import test from 'node:test'
import { LOG_ARGS, LOG_FILE, pageDates } from '../scripts/lib/page-dates.mjs'

const noon = (day) => Date.parse(`${day}T12:00:00Z`)

function tempDir(t) {
  const dir = mkdtempSync(join(tmpdir(), 'gaia-page-dates-'))
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  return dir
}

function repo(t) {
  const root = tempDir(t)
  const app = join(root, 'apps/docs')
  mkdirSync(join(app, 'content'), { recursive: true })
  const git = (args, env = {}) =>
    execFileSync('git', ['-c', 'user.name=t', '-c', 'user.email=t@example.test', '-c', 'commit.gpgsign=false', ...args], {
      cwd: root,
      env: { ...process.env, ...env },
      stdio: 'pipe'
    })
  git(['init', '-q'])
  const commit = (file, text, when) => {
    writeFileSync(join(app, 'content', file), text)
    git(['add', '.'])
    git(['commit', '-q', '-m', file], { GIT_COMMITTER_DATE: when, GIT_AUTHOR_DATE: when })
  }
  commit('a.md', 'one', '2026-01-05T10:00:00+01:00')
  commit('b.md', 'one', '2026-02-06T00:30:00+01:00')
  commit('a.md', 'two', '2026-03-07T10:00:00+01:00')
  return { root, app, git }
}

const expected = { 'content/a.md': noon('2026-03-07'), 'content/b.md': noon('2026-02-06') }

test('every page gets the day of its own last commit', (t) => {
  assert.deepEqual(pageDates(repo(t).app), expected)
})

test('without git history the dates come from the log file', (t) => {
  const { app } = repo(t)
  const dir = tempDir(t)
  assert.deepEqual(pageDates(dir), {})
  writeFileSync(join(dir, LOG_FILE), execFileSync('git', LOG_ARGS, { cwd: app }))
  assert.deepEqual(pageDates(dir), expected)
})

test('a shallow clone gives no dates', (t) => {
  const { root } = repo(t)
  const dir = join(tempDir(t), 'clone')
  execFileSync('git', ['clone', '-q', '--depth', '1', `file://${root}`, dir], { stdio: 'pipe' })
  assert.deepEqual(pageDates(join(dir, 'apps/docs')), {})
})

test('make writes the log with the same git arguments', () => {
  const makefile = readFileSync(new URL('../../../Makefile', import.meta.url), 'utf8')
  const quoted = LOG_ARGS.map((arg) => (arg.includes(' ') ? `'${arg}'` : arg)).join(' ')
  assert.ok(makefile.includes(`git -C apps/docs ${quoted} > apps/docs/${LOG_FILE}`))
  assert.match(makefile, /^docs-image: docs-page-dates$/m)
  assert.match(makefile, /^docs-up: docs-page-dates$/m)
})
