// The blocks of the integration guides and the skills, as a reader pastes them:
// into bash or zsh with no `errexit`. A block must stop at its first failure,
// end with an error, leave the shell open and leave no secrets file behind. The
// guide runner cannot show this, because it runs every block with `-e` and
// replaces the download blocks altogether. docker, curl, tar and sleep are stubs.
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { existsSync } from 'node:fs'
import { chmod, mkdir, mkdtemp, readdir, readFile, rm, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { runnableBlocks, validateBlock } from '../scripts/lib/extract-commands.mjs'

const APP_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const SKILLS = '../../.claude/skills'
const PAGES = [
  'content/integrations/go.md',
  'content/integrations/rust-actix.md',
  'content/integrations/nextjs.md',
  ...['', '-go', '-rust-actix', '-nextjs'].map((s) => `${SKILLS}/consuming-gaia-secrets${s}/SKILL.md`)
]
const SERVICES = ['go-service', 'rust-actix', 'nextjs', 'my-service']

// A call is logged, and the call number FAIL_AT fails.
const STUB = `#!/bin/sh
name=\${0##*/}
echo "$name $*" >> "$LOG"
[ "$(($(wc -l < "$LOG")))" -eq "\${FAIL_AT:-0}" ] && exit 7
if [ "$name" = tar ]; then
  mkdir -p "$4/examples/go-service" "$4/examples/rust-actix" "$4/examples/nextjs"
else
  # Also every text a block waits for in the log, so its loop ends at once.
  echo '<h1>Secret loaded (34 characters)</h1>'
  echo 'the Gaia daemon is locked, that file does not exist, permission denied'
fi
`

const SHELLS = [
  { shell: 'bash', args: ['--norc', '--noprofile'] },
  { shell: 'zsh', args: ['-f'] }
].map((s) => ({ ...s, missing: spawnSync(s.shell, [...s.args, '-c', 'true'], { env: { PATH: '/usr/bin:/bin' } }).status !== 0 }))

/** Pastes `code` into the shell and reports what was called and what is left. */
async function paste({ shell, args }, code, failAt = 0) {
  const root = await mkdtemp(path.join(os.tmpdir(), 'gaia-paste-'))
  try {
    const bin = path.join(root, 'bin')
    const project = path.join(root, 'gaia-compose')
    await mkdir(bin)
    await mkdir(path.join(project, 'seed'), { recursive: true })
    for (const name of ['docker', 'curl', 'tar']) await writeFile(path.join(bin, name), STUB)
    await writeFile(path.join(bin, 'sleep'), '#!/bin/sh\n')
    for (const name of await readdir(bin)) await chmod(path.join(bin, name), 0o755)
    for (const name of SERVICES) {
      const creds = path.join(project, 'state', 'creds', name)
      await mkdir(creds, { recursive: true })
      for (const file of [`${name}.crt`, `${name}.crt.aside`, `${name}.key`]) await writeFile(path.join(creds, file), 'x')
    }
    const log = path.join(root, 'calls')
    await writeFile(log, '')
    // The line after the block is printed only by a shell that is still open.
    const run = spawnSync(shell, args, {
      input: `${code}\necho "status=$?"\n`,
      encoding: 'utf8',
      env: { PATH: `${bin}:/usr/bin:/bin`, HOME: root, TMPDIR: root, LOG: log, FAIL_AT: String(failAt) }
    })
    const status = /^status=(\d+)$/m.exec(run.stdout)?.[1]
    return {
      status: status === undefined ? undefined : Number(status),
      output: run.stdout + run.stderr,
      calls: (await readFile(log, 'utf8')).split('\n').filter(Boolean),
      secrets: (await readdir(path.join(project, 'seed'))).filter((f) => f.endsWith('-secrets.json')),
      copied: SERVICES.filter((name) => existsSync(path.join(project, name)))
    }
  } finally {
    await rm(root, { recursive: true, force: true })
  }
}

const blocks = []
for (const page of PAGES) {
  blocks.push(...runnableBlocks(await readFile(path.join(APP_DIR, page), 'utf8'), page))
}
const guarded = blocks.filter((b) => b.code.includes('\n(set -eu; cd '))
const where = (block) => `${block.file}:${block.line}`
const holding = (text) => guarded.filter((b) => b.code.includes(text))

test('every block of the pasted pages meets the contract', () => {
  assert.deepEqual(blocks.flatMap(validateBlock), [])
  assert.ok(holding('curl -fsSL -o').length >= 6, 'the download blocks')
  assert.ok(holding('secrets import').length >= 4, 'the import blocks')
})

test('the contract refuses an unguarded block and a secrets file without its trap', () => {
  const problems = (file, ...body) => validateBlock({ file, line: 1, code: ['cd ~/x', '# Requires: none', ...body].join('\n') })
  const file = 'content/integrations/go.md'
  const write = "cat > seed/a-secrets.json <<'EOF'"
  assert.match(problems(file, 'true', 'true').join(), /several commands/)
  assert.match(problems(file, '(set -eu; cd ~/x', 'true', ')', 'true').join(), /several commands/)
  assert.match(problems(file, '(set -eu; cd ~/y', 'true', ')').join(), /several commands/)
  assert.match(problems(`${SKILLS}/consuming-gaia-secrets/SKILL.md`, 'true', 'true').join(), /several commands/)
  assert.match(problems(file, '(set -eu; cd ~/x', write, 'EOF', ')').join(), /trap/)
  assert.deepEqual(problems(file, '(set -eu; cd ~/x', "trap 'rm -f seed/a-secrets.json' EXIT", "trap 'exit 130' INT TERM HUP", write, 'EOF', ')'), [])
  assert.equal(problems(file, '(set -eu; cd ~/x', "trap 'rm -f seed/a-secrets.json' EXIT", write, 'EOF', ')').length, 1, 'an interrupt is not covered')
  assert.deepEqual(problems(file, 'export A=b', '(set -eu; cd ~/x', 'true', ')'), [])
  assert.deepEqual(problems(file, 'true'), [])
  // Pages outside the integration guides and the skills are not held to it.
  assert.deepEqual(problems('content/quickstart.md', 'true', 'true'), [])
})

for (const shell of SHELLS) {
  const skip = shell.missing && `${shell.shell} is not installed`

  test(`${shell.shell}: each block passes when every command does, and fails at the first that does not`, { skip }, async () => {
    for (const block of guarded) {
      const good = await paste(shell, block.code)
      assert.equal(good.status, 0, `${where(block)}: ${good.output}`)
      assert.deepEqual(good.secrets, [], where(block))

      const bad = await paste(shell, block.code, 1)
      assert.ok(bad.status > 0, `${where(block)}: status ${bad.status}: ${bad.output}`)
      // `up ... || { logs; exit 1; }` shows the log of the failure, and no more.
      const wanted = block.code.includes('|| {') ? 2 : 1
      assert.equal(bad.calls.length, wanted, `${where(block)}: ${bad.calls.join(' | ')}`)
      assert.deepEqual(bad.secrets, [], where(block))
      assert.deepEqual(bad.copied, [], where(block))
    }
  })

  test(`${shell.shell}: a failed download step copies nothing`, { skip }, async () => {
    for (const block of holding('curl -fsSL -o')) {
      for (const failAt of [1, 2]) {
        const run = await paste(shell, block.code, failAt)
        assert.ok(run.status > 0, `${where(block)}: ${run.output}`)
        assert.equal(run.calls.length, failAt, `${where(block)}: ${run.calls.join(' | ')}`)
        assert.deepEqual(run.copied, [], where(block))
      }
    }
  })

  test(`${shell.shell}: a failed import leaves no secrets file`, { skip }, async () => {
    for (const block of holding('secrets import')) {
      const importAt = (await paste(shell, block.code)).calls.findIndex((c) => c.includes('secrets import')) + 1
      assert.ok(importAt > 0, where(block))
      const run = await paste(shell, block.code, importAt)
      assert.ok(run.status > 0, `${where(block)}: ${run.output}`)
      assert.deepEqual(run.secrets, [], where(block))
    }
  })

  test(`${shell.shell}: without its guard the register block goes on after a failure`, { skip }, async () => {
    const block = holding('clients register').find((b) => b.code.includes('secrets import'))
    const unguarded = block.code.split('\n').filter((l) => !l.startsWith('(set -eu;') && l !== ')' && !l.startsWith('trap ')).join('\n')
    const run = await paste(shell, unguarded, 1)
    assert.ok(run.calls.some((c) => c.includes('secrets import')), run.output)
  })
}
