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

/**
 * Whether a block tests for the vars file before it writes it: an `if`/`test`/`[ ]`
 * on the path appears earlier in the code than the redirect that writes it.
 */
export function guardsBeforeWrite(code) {
  const write = /^\s*\}\s*>\s*~\/\.gaia\/ansible-vars\.yml\s*$/m.exec(code)
  if (!write) return false
  const before = code.slice(0, write.index)
  return /(^|\n)\s*if\s+(\[\s+-[ef]\s+|test\s+-[ef]\s+)~\/\.gaia\/ansible-vars\.yml\b/.test(before)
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

test('ansible-rerun: guide step 3 tests for the vars file before writing it', async () => {
  const writers = (await blocksOf(GUIDE)).filter(writesVarsFile)
  assert.equal(writers.length, 1, `${GUIDE} has exactly one block that writes ~/.gaia/ansible-vars.yml`)
  assert.equal(guardsBeforeWrite(writers[0].code), true, `${GUIDE}:${writers[0].line} writes the vars file without testing for it first`)
  assert.match(writers[0].code, /ansible-vars\.yml already exists; leaving it as it is/)
  assert.match(writers[0].code, /stat -c '%a' ~\/\.gaia\/ansible-vars\.yml\s*$/, 'the last line stays the mode check')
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
