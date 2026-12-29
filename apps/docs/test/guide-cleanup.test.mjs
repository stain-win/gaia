// An interrupted run cleans up (D-23): a sandbox holds client keys and a
// passphrase file, so it must be gone when the runner's process has ended. The
// runner is started as a child with a temporary spec whose block writes a marker
// and sleeps; no daemon and no Docker are needed. Each test owns its TMPDIR, so
// it sees only its own sandbox, and signals only the child it started.
import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import { mkdir, mkdtemp, readdir, readFile, rm, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'

const APP_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const RUN_GUIDE = path.join(APP_DIR, 'scripts', 'run-guide.mjs')

const block = (...commands) => ['```sh', 'cd ~', '# Requires: none', ...commands, '```', ''].join('\n')
const done = ['```text', 'done', '```', ''].join('\n')

// Where a block's shell writes what the test needs to know.
const ANNOUNCE = [
  'printf key > "$HOME/client.key"',
  'printf %s "$HOME" > "$T/sandbox"',
  'printf %s "$$" > "$T/block.pid"'
]
const COUNT_TEARDOWN = 'echo ran >> "$T/teardown.log"'

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

async function waitFor(file) {
  const end = Date.now() + 20_000
  while (Date.now() < end) {
    if (existsSync(file) && (await readFile(file, 'utf8')) !== '') return
    await sleep(25)
  }
  throw new Error(`${path.basename(file)} never appeared`)
}

/**
 * Start the runner on a temporary page, hand it to `act`, and report how it
 * ended and what it left behind.
 */
async function interrupted({ page, teardown = COUNT_TEARDOWN, args = [] }, act) {
  const root = await mkdtemp(path.join(os.tmpdir(), 'gaia-cleanup-test-'))
  const tmp = path.join(root, 'tmp')
  await mkdir(tmp)
  // Neighbours the run did not create: a sandbox of another run, and a process.
  const neighbour = path.join(tmp, 'gaia-guide-neighbour')
  await mkdir(neighbour)
  const bystander = spawn('sleep', ['60'], { detached: true, stdio: 'ignore' })
  await writeFile(path.join(root, 'page.md'), page)
  await writeFile(path.join(root, 'waivers.txt'), '{"waivers": []}')
  await writeFile(
    path.join(root, 'fixture.yaml'),
    JSON.stringify({ source: path.join(root, 'page.md'), env: 'dir', after: [], teardown, timeout_seconds: 60 })
  )
  const child = spawn(
    process.execPath,
    [RUN_GUIDE, 'fixture', '--specs-dir', root, '--waivers', path.join(root, 'waivers.txt'), ...args],
    { env: { ...process.env, TMPDIR: tmp, T: root }, stdio: ['ignore', 'pipe', 'pipe'] }
  )
  const chunks = []
  child.stdout.on('data', (d) => chunks.push(d.toString()))
  child.stderr.on('data', (d) => chunks.push(d.toString()))
  const exit = new Promise((resolve) => child.on('exit', (code, signal) => resolve({ code, signal })))
  try {
    await act({ child, root, wait: (name) => waitFor(path.join(root, name)) })
    const { code, signal } = await exit
    const read = async (name) => (existsSync(path.join(root, name)) ? readFile(path.join(root, name), 'utf8') : '')
    const sandbox = await read('sandbox')
    return {
      code,
      signal,
      sandboxKept: sandbox !== '' && existsSync(sandbox),
      left: (await readdir(tmp)).filter((n) => n.startsWith('gaia-guide-') && n !== path.basename(neighbour)),
      neighbourKept: existsSync(neighbour),
      bystanderAlive: bystander.exitCode === null && bystander.signalCode === null,
      teardowns: (await read('teardown.log')).split('\n').filter(Boolean).length,
      nextBlockRan: existsSync(path.join(root, 'next')),
      output: chunks.join('')
    }
  } finally {
    if (child.exitCode === null && child.signalCode === null) child.kill('SIGKILL')
    bystander.kill('SIGKILL')
    // A block the runner did not stop is this test's to stop: its group only.
    const pid = existsSync(path.join(root, 'block.pid')) ? Number(await readFile(path.join(root, 'block.pid'), 'utf8')) : 0
    if (pid > 1) {
      try {
        process.kill(-pid, 'SIGKILL')
      } catch {
        /* already gone */
      }
    }
    await rm(root, { recursive: true, force: true })
  }
}

const SLEEPING = block(...ANNOUNCE, 'sleep 60') + block('echo done') + done

const removed = (result) => {
  assert.equal(result.sandboxKept, false, `the sandbox is still there\n${result.output}`)
  assert.deepEqual(result.left, [], result.output)
  assert.equal(result.teardowns, 1, result.output)
  assert.equal(result.neighbourKept, true, 'another sandbox was removed')
  assert.equal(result.bystanderAlive, true, 'a process the run did not start was stopped')
}

for (const [sig, code] of [['SIGINT', 130], ['SIGTERM', 143]]) {
  test(`${sig} during a block removes the sandbox before the process ends, and exits ${code}`, async () => {
    const result = await interrupted({ page: SLEEPING }, async ({ child, wait }) => {
      await wait('block.pid')
      child.kill(sig)
    })
    removed(result)
    assert.equal(result.code, code, result.output)
  })
}

test('--keep still keeps the sandbox of an interrupted run', async () => {
  const result = await interrupted({ page: SLEEPING, args: ['--keep'] }, async ({ child, wait }) => {
    await wait('block.pid')
    child.kill('SIGINT')
  })
  assert.equal(result.sandboxKept, true, result.output)
  assert.equal(result.teardowns, 1, result.output)
  assert.equal(result.code, 130, result.output)
})

test('more signals during the cleanup do not end the process before the sandbox is removed', async () => {
  const teardown = `${COUNT_TEARDOWN}; sleep 2`
  const result = await interrupted({ page: SLEEPING, teardown }, async ({ child, wait }) => {
    await wait('block.pid')
    child.kill('SIGINT')
    await wait('teardown.log')
    child.kill('SIGINT')
    await sleep(100)
    child.kill('SIGTERM')
    await sleep(100)
    child.kill('SIGTERM')
  })
  removed(result)
  assert.equal(result.signal, null, result.output)
  assert.equal(result.code, 130, 'the first signal decides the exit code')
})

test('a signal during the clean-up of a finished run does not cut it short', async () => {
  const page = block(...ANNOUNCE, 'echo done') + done
  const teardown = `${COUNT_TEARDOWN}; sleep 2`
  const result = await interrupted({ page, teardown }, async ({ child, wait }) => {
    await wait('teardown.log')
    child.kill('SIGINT')
  })
  removed(result)
  assert.equal(result.code, 130, result.output)
})

test('an interrupted run starts no further block', async () => {
  // The first block ends by itself while the teardown is still running.
  const page = block(...ANNOUNCE, 'sleep 1') + block('echo x > "$T/next"', 'echo done') + done
  const teardown = `${COUNT_TEARDOWN}; sleep 2`
  const result = await interrupted({ page, teardown }, async ({ child, wait }) => {
    await wait('block.pid')
    child.kill('SIGINT')
  })
  removed(result)
  assert.equal(result.nextBlockRan, false, result.output)
  assert.equal(result.code, 130, result.output)
})
