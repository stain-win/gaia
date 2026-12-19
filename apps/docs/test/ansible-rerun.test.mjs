// Static guard for the Ansible re-run proof (CR-02, plan 03-22).
//
// The Ansible guide (content/deployment/ansible.md) writes ~/.gaia/ansible-vars.yml in
// step 3. Before this guard existed, running that block a second time replaced the
// passphrase in the vars file, and the next play then handed the role a passphrase that
// did not open the existing database. The executed half of the proof is the guide spec
// data/guides/deployment-ansible-rerun.yaml (page test/guides/ansible-rerun.md), which CI
// runs after the full Ansible guide in the same container; this file keeps the static
// half cheap: the guard exists, the replayed block is the guide's block, and the two
// pages agree on the release they install.
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import { parse as parseYaml } from 'yaml'
import { runnableBlocks } from '../scripts/lib/extract-commands.mjs'

const APP_DIR = fileURLToPath(new URL('..', import.meta.url))
const GUIDE = 'content/deployment/ansible.md'
const RERUN = 'test/guides/ansible-rerun.md'
const SPEC = 'data/guides/deployment-ansible-rerun.yaml'

const blocksOf = async (file) => runnableBlocks(await readFile(path.join(APP_DIR, file), 'utf8'), file)

/** The block that writes the vars file: it redirects into ~/.gaia/ansible-vars.yml. */
const writesVarsFile = (b) => /^\s*\}\s*>\s*~\/\.gaia\/ansible-vars\.yml\s*$/m.test(b.code)

const VARS_PATH = String.raw`(?:~|\$HOME|\$\{HOME\})/\.gaia/ansible-vars\.yml`
// A plain existence test of the vars file and nothing else: `[ -e F ]`, `[[ -f F ]]`,
// `test -e F`, each optionally negated with `!` inside or outside. A compound condition
// (`&&`, `||`, a command substitution) is not matched, so it never counts as a guard.
const PLAIN_TEST = new RegExp(
  String.raw`^(!\s*)?(?:\[\[?|test)\s+(!\s+)?-[ef]\s+"?${VARS_PATH}"?\s*(?:\]\]?)?$`
)

/** Whether `cond` is a plain test of the vars file, and whether it is negated (true = file absent). */
function parseCondition(cond) {
  const m = PLAIN_TEST.exec(cond.trim())
  if (!m) return null
  return { negated: Boolean(m[1]) !== Boolean(m[2]) }
}

/**
 * Whether the line that writes the vars file runs only when the file is absent.
 *
 * A small line-based reader of sh `if` / `then` / `elif` / `else` / `fi`. It keeps a stack of
 * the open `if` blocks, each with the plain test it started with (or none) and the branch the
 * current line is in. The write is protected only when some enclosing `if` tests the vars file
 * with -e or -f and the write sits in the branch that runs when the file is absent: the `else`
 * branch of a positive test, or the `then` branch of a negated one. No enclosing `if`, an `if`
 * already closed by `fi`, the `then` branch of a positive test, the `else` branch of a negated
 * one, and any `elif` branch do not protect it. Anything the reader does not recognise fails
 * closed.
 */
export function guardsBeforeWrite(code) {
  const stack = []
  for (const raw of code.split('\n')) {
    const line = raw.trim()
    if (line === '' || line.startsWith('#')) continue
    if (/^\}\s*>\s*~\/\.gaia\/ansible-vars\.yml$/.test(line)) {
      return stack.some((f) => f.test !== null && (f.test.negated ? f.branch === 'then' : f.branch === 'else'))
    }
    let rest = line
    let m = /^if\s+(.*)$/.exec(rest)
    if (m) {
      const [cond, ...after] = m[1].split(/;\s*then\b/)
      stack.push({ test: parseCondition(cond), branch: 'cond' })
      if (after.length) {
        stack[stack.length - 1].branch = 'then'
        rest = after.join(';then')
      } else continue
    } else if ((m = /^elif\s+(.*)$/.exec(rest))) {
      const top = stack[stack.length - 1]
      if (top) top.branch = /;\s*then\b/.test(m[1]) ? 'elif-then' : 'elif-cond'
      continue
    } else if (/^then\b/.test(rest)) {
      const top = stack[stack.length - 1]
      if (top) top.branch = top.branch === 'elif-cond' ? 'elif-then' : 'then'
      rest = rest.replace(/^then\b/, '')
    }
    // Words that can follow on the same line (`then echo kept; fi`, `else`, `fi`).
    for (const word of rest.split(/[;\s]+/)) {
      const top = stack[stack.length - 1]
      if (word === 'else' && top) top.branch = 'else'
      else if (word === 'fi') stack.pop()
    }
  }
  return false
}

test('ansible-rerun: the helper tells a guarded vars-file block from an unguarded one', () => {
  const unguarded = [
    'cd ~',
    '# Requires: none',
    'umask 077',
    '{',
    '  printf x',
    '} > ~/.gaia/ansible-vars.yml'
  ].join('\n')
  const guarded = [
    'cd ~',
    '# Requires: none',
    'if [ -e ~/.gaia/ansible-vars.yml ]; then',
    '  echo kept',
    'else',
    '  {',
    '    printf x',
    '  } > ~/.gaia/ansible-vars.yml',
    'fi'
  ].join('\n')
  const guardAfter = ['cd ~', '# Requires: none', '{', '  printf x', '} > ~/.gaia/ansible-vars.yml', 'if [ -e ~/.gaia/ansible-vars.yml ]; then', 'true', 'fi'].join('\n')
  assert.equal(guardsBeforeWrite(unguarded), false)
  assert.equal(guardsBeforeWrite(guarded), true)
  assert.equal(guardsBeforeWrite(guardAfter), false, 'a test after the write does not protect the file')
})

const WRITE_BLOCK = ['{', '  printf x', '} > ~/.gaia/ansible-vars.yml']

test('guardsBeforeWrite rejects a guard closed before the write', () => {
  const closedBefore = ['cd ~', '# Requires: none', 'if [ -e ~/.gaia/ansible-vars.yml ]; then echo kept; fi', ...WRITE_BLOCK].join('\n')
  assert.equal(guardsBeforeWrite(closedBefore), false)
  const closedMultiLine = ['cd ~', 'if [ -e ~/.gaia/ansible-vars.yml ]; then', '  echo kept', 'fi', ...WRITE_BLOCK].join('\n')
  assert.equal(guardsBeforeWrite(closedMultiLine), false)
})

test('guardsBeforeWrite rejects a write in the then branch of a positive test', () => {
  const thenOfPositive = ['cd ~', 'if [ -e ~/.gaia/ansible-vars.yml ]; then', ...WRITE_BLOCK, 'fi'].join('\n')
  assert.equal(guardsBeforeWrite(thenOfPositive), false)
  const thenOwnLine = ['cd ~', 'if test -f ~/.gaia/ansible-vars.yml', 'then', ...WRITE_BLOCK, 'fi'].join('\n')
  assert.equal(guardsBeforeWrite(thenOwnLine), false)
})

test('guardsBeforeWrite accepts a write in the then branch of a negated test', () => {
  const negated = ['cd ~', 'if [ ! -e ~/.gaia/ansible-vars.yml ]; then', ...WRITE_BLOCK, 'fi'].join('\n')
  assert.equal(guardsBeforeWrite(negated), true)
})

test('guardsBeforeWrite follows else, elif, nesting and the negated forms of the test', () => {
  const F = '~/.gaia/ansible-vars.yml'
  const yes = (name, lines) => assert.equal(guardsBeforeWrite(lines.join('\n')), true, name)
  const no = (name, lines) => assert.equal(guardsBeforeWrite(lines.join('\n')), false, name)
  yes('else of a positive -f test, then on its own line', [`if [ -f ${F} ]`, 'then', '  echo kept', 'else', ...WRITE_BLOCK, 'fi'])
  yes('test form, negated with !', [`if ! test -e ${F}; then`, ...WRITE_BLOCK, 'fi'])
  yes('bracket negated outside', [`if ! [ -e ${F} ]; then`, ...WRITE_BLOCK, 'fi'])
  yes('nested: an unrelated if inside the protected branch', [`if [ -e ${F} ]; then`, '  echo kept', 'else', '  if [ -d ~/.gaia ]; then', '    umask 077', '  fi', ...WRITE_BLOCK, 'fi'])
  no('else of a negated test', [`if [ ! -e ${F} ]; then`, '  echo fresh', 'else', ...WRITE_BLOCK, 'fi'])
  no('elif branch does not protect', [`if [ -e ${F} ]; then`, '  echo kept', 'elif [ -d ~/.gaia ]; then', ...WRITE_BLOCK, 'fi'])
  no('the test is on another path', ['if [ -e ~/.gaia/other.yml ]; then', '  echo kept', 'else', ...WRITE_BLOCK, 'fi'])
  no('a compound condition is not a plain test', [`if [ -e ${F} ] || true; then`, '  echo kept', 'else', ...WRITE_BLOCK, 'fi'])
  no('the guard closed before an else of another if', [`if [ -e ${F} ]; then`, '  echo kept', 'fi', 'if [ -d ~/.gaia ]; then', '  echo dir', 'else', ...WRITE_BLOCK, 'fi'])
  no('no if at all', WRITE_BLOCK)
})

test('ansible-rerun: guide step 3 tests for the vars file before writing it', async () => {
  const writers = (await blocksOf(GUIDE)).filter(writesVarsFile)
  assert.equal(writers.length, 1, `${GUIDE} has exactly one block that writes ~/.gaia/ansible-vars.yml`)
  assert.equal(guardsBeforeWrite(writers[0].code), true, `${GUIDE}:${writers[0].line} writes the vars file without testing for it first`)
  assert.match(writers[0].code, /ansible-vars\.yml already exists; leaving it as it is/)
  assert.match(writers[0].code, /stat -c '%a' ~\/\.gaia\/ansible-vars\.yml\s*$/, 'the last line stays the mode check')
})

/** The guide's prose: fenced code blocks removed, split into sections at the `## ` headings. */
const proseSections = async (file) => {
  const text = (await readFile(path.join(APP_DIR, file), 'utf8')).replace(/^```[\s\S]*?^```[^\n]*$/gm, '')
  const sections = { intro: '' }
  let key = 'intro'
  for (const line of text.split('\n')) {
    const h = /^##\s+(\d+)\./.exec(line)
    if (h) {
      key = h[1]
      sections[key] = ''
    } else if (/^##\s/.test(line)) {
      key = line
      sections[key] = ''
    }
    sections[key] += line + '\n'
  }
  return { sections, all: Object.values(sections).join('\n') }
}

test('the ansible guide prose states the prerequisites and the become password', async () => {
  const { sections, all } = await proseSections(GUIDE)
  const beforeStep1 = sections.intro
  assert.match(beforeStep1, /`sudo apt-get install -y python3-venv`/, 'the intro tells Debian and Ubuntu readers to install python3-venv before step 1')
  assert.match(beforeStep1, /Debian/)
  for (const need of ['curl', 'ca-certificates', 'tar']) {
    assert.match(all, new RegExp(`\\b${need}\\b`), `the prose names ${need} as a target-host requirement`)
  }
  assert.match(all, /target host/i, 'the prerequisites are stated as target-host requirements')
  for (const step of ['4', '6']) {
    assert.match(sections[step], /--ask-become-pass/, `step ${step} prose mentions --ask-become-pass`)
    assert.match(sections[step], /\bsudo\b/, `step ${step} prose says the play uses sudo`)
  }
})

test('the ansible guide keeps the step-1 Requires line and states re-run behaviour the role has', async () => {
  const guide = await readFile(path.join(APP_DIR, GUIDE), 'utf8')
  assert.match(guide, /^# Requires: python3$/m, 'python3-venv is a package, not a command: it stays out of the Requires line')
  const { sections } = await proseSections(GUIDE)
  assert.doesNotMatch(sections['6'], /never replaces it/, 'the absolute never-replaced claim is gone')
  assert.doesNotMatch(sections['6'], /reports what it changed/, 'the page does not promise a change report on an unchanged run')
  assert.match(sections['6'], /does not restart the daemon/, 'an unchanged second run restarts nothing')
  assert.match(sections['6'], /non-empty passphrase file/, 'a non-empty passphrase file is the thing that is never replaced')
  assert.match(sections['6'], /empty one is rewritten/, 'an empty file is rewritten')
  assert.match(sections['6'], /stops the play/, 'a missing file with no gaia_passphrase stops the play')
  // RO-04: the check runs from service.yml, after install, configuration and certificates.
  assert.doesNotMatch(sections['6'], /before anything is changed/, 'the play does not stop before anything is changed')
  assert.match(sections['6'], /after the install, configuration and certificate steps have already run/, 'the page says what has run when the play stops')
})

test('the role and its README do not claim that a stopped play changed nothing (RO-04)', async () => {
  const root = path.join(APP_DIR, '..', '..')
  const files = ['deploy/ansible/README.md', 'deploy/ansible/roles/gaia/tasks/passphrase.yml', 'deploy/ansible/roles/gaia/tasks/service.yml']
  for (const file of files) {
    const text = await readFile(path.join(root, file), 'utf8')
    assert.doesNotMatch(text, /nothing was changed|before anything is changed|changes nothing before/i, `${file} claims a stopped play changed nothing`)
  }
  const readme = await readFile(path.join(root, 'deploy/ansible/README.md'), 'utf8')
  assert.match(readme, /after the install, configuration and\s+certificate steps have already run/, 'the troubleshooting entry says what ran before the stop')
})

test('ansible-rerun: the re-run page replays the guide step-3 block verbatim', async () => {
  const guide = (await blocksOf(GUIDE)).filter(writesVarsFile)
  const rerun = (await blocksOf(RERUN)).filter(writesVarsFile)
  assert.equal(guide.length, 1)
  assert.ok(rerun.length >= 1, `${RERUN} has a runnable block that writes the vars file`)
  assert.ok(
    rerun.some((b) => b.code === guide[0].code),
    `${RERUN} must contain the code of ${GUIDE}:${guide[0].line} unchanged`
  )
})

test('ansible-rerun: every gaia_version= on the re-run page equals the guide', async () => {
  const versions = async (file) => {
    const found = []
    for (const b of await blocksOf(file)) for (const m of b.code.matchAll(/gaia_version=(\S+)/g)) found.push(m[1])
    return found
  }
  const guide = new Set(await versions(GUIDE))
  assert.equal(guide.size, 1, `${GUIDE} installs exactly one release`)
  const [release] = [...guide]
  const rerun = await versions(RERUN)
  assert.ok(rerun.length >= 1, `${RERUN} passes gaia_version to the play`)
  assert.deepEqual(
    rerun.filter((v) => v !== release),
    [],
    `${RERUN} installs a different release than ${GUIDE}`
  )
})

test('ansible-rerun: the spec chains after the Ansible guide and runs the page in the same container', async () => {
  const spec = parseYaml(await readFile(path.join(APP_DIR, SPEC), 'utf8'))
  assert.deepEqual(spec.after, ['deployment-ansible'])
  assert.equal(spec.env, 'systemd')
  assert.equal(spec.source, RERUN)
})
