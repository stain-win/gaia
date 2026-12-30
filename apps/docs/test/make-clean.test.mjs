// `make clean` once ran `rm -rf` on libs/rust and libs/js, hand-written source
// included. It may delete only what Git ignores, plus the Go code that
// `make all` generates again. `make -n` prints the recipe without running it.
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import test from 'node:test'

const root = fileURLToPath(new URL('../../../', import.meta.url))
const run = (cmd, ...args) => spawnSync(cmd, args, { cwd: root, encoding: 'utf8' })
const regenerated = ['apps/gaia/proto/*.pb.go']

test('make clean deletes no tracked source file', () => {
  const dry = run('make', '-n', 'clean')
  assert.equal(dry.status, 0, dry.stderr)
  const targets = dry.stdout
    .split('\n')
    .filter((line) => line.startsWith('rm '))
    .flatMap((line) => line.split(/\s+/).slice(1))
    .filter((word) => !word.startsWith('-'))
  assert.ok(targets.length > 0, 'the recipe removes nothing, or this test no longer reads it')
  for (const target of targets.filter((t) => !regenerated.includes(t))) {
    const tracked = run('git', 'ls-files', '--', target)
    assert.equal(tracked.status, 0, tracked.stderr)
    assert.equal(tracked.stdout, '', `make clean deletes tracked files under ${target}`)
  }
})
