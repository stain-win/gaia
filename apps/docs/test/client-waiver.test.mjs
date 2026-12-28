// The client waiver (D-24, D-29): one committed, version-keyed list that lets an
// intentional break merge. It inverts only the run with the published client,
// only for the stated message, only in the tested page. The rules are tried on
// the pure functions, and on the real runner with fixture pages whose blocks
// only print, write and exit: nothing here needs Go or Docker.
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { existsSync } from 'node:fs'
import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { parse as parseYaml } from 'yaml'
import { RECIPES } from '../scripts/lib/client-swap.mjs'
import * as runner from '../scripts/run-guide.mjs'

const APP_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const REPO_ROOT = path.resolve(APP_DIR, '..', '..')
const RUN_GUIDE = path.join(APP_DIR, 'scripts', 'run-guide.mjs')
const COMMITTED = path.join(APP_DIR, 'data', 'client-waiver.yaml')

// Loaded inside each test, so a missing module fails that test and no other.
const waiverModule = () => import('../scripts/lib/client-waiver.mjs')

// The rust and js recipes arrive later, so the tests bring their own pins.
const PINS = { go: 'v0.0.0-20261223150011-ac493a6bf89c', rust: '0.0.2', js: '0.0.2' }

const entry = (lang, over = {}) => ({
  lang,
  version: PINS[lang],
  expected_failure: `${lang} client: unknown wire format`,
  reason: `the ${lang} wire format changes in this pull request`,
  ...over
})
const file = (...waivers) => ({ waivers })

const HERO = { name: 'deployment-docker-compose', spec: { client: { lang: 'go', dir: '~/gaia-compose/app' } } }
const example = (name, lang) => ({ name, spec: { client: { lang, dir: `~/gaia-compose/${name}` } } })
const GO_CHAIN = [HERO, example('integration-go', 'go')]
const RUST_CHAIN = [HERO, example('integration-rust', 'rust')]

const passed = { ok: true, reason: '' }
const failed = (spec, output) => ({ ok: false, reason: `${spec}.md:9: exit 1`, spec, output, exited: true })

/** Validate and judge as the runner does. */
async function judged(chain, waivers, result, { localLibs = false } = {}) {
  const { judgeRun, validateWaivers } = await waiverModule()
  return judgeRun(chain, validateWaivers(file(...waivers), PINS), { localLibs, result })
}

async function switched(chain, waivers) {
  const { prerequisiteSwitches, validateWaivers } = await waiverModule()
  return prerequisiteSwitches(chain, validateWaivers(file(...waivers), PINS))
}

// --- the committed file ---

// The list may hold entries (D-24): this is the only test that reads it, and it
// does not ask for it to be empty. Every fixture run below brings its own file.
test('the committed list is valid for the committed pins', async () => {
  const { validateWaivers } = await waiverModule()
  const pins = Object.fromEntries(
    await Promise.all(Object.entries(RECIPES).map(async ([lang, recipe]) => [lang, await recipe.pin(REPO_ROOT)]))
  )
  const text = await readFile(COMMITTED, 'utf8')
  assert.doesNotThrow(() => validateWaivers(parseYaml(text), pins))
})

// --- validation ---

test('a waiver with a blank or missing field, an unknown key or a short message is refused', async () => {
  const { validateWaivers } = await waiverModule()
  for (const key of ['lang', 'version', 'expected_failure', 'reason']) {
    for (const value of ['', '   ', undefined, null, 7]) {
      const bad = { ...entry('go'), [key]: value }
      assert.throws(() => validateWaivers(file(bad), PINS), /waiver/, `${key}=${JSON.stringify(value)}`)
    }
  }
  assert.throws(() => validateWaivers(file(entry('go', { until: 'June' })), PINS), /unknown key "until"/)
  assert.throws(() => validateWaivers(file(entry('go', { expected_failure: 'error' })), PINS), /12 characters/)
  assert.throws(() => validateWaivers(file(entry('go', { expected_failure: `error${' '.repeat(20)}` })), PINS), /12 characters/)
  assert.equal(validateWaivers(file(entry('go', { expected_failure: 'twelve chars' })), PINS).length, 1)
  for (const parsed of [null, [], 'waivers', {}, { waivers: null }, { waivers: {} }, { waivers: [null] }, { waivers: [], extra: 1 }]) {
    assert.throws(() => validateWaivers(parsed, PINS), /waiver/, JSON.stringify(parsed))
  }
})

test('two waivers for one language are refused, never resolved by their order', async () => {
  const { validateWaivers } = await waiverModule()
  const other = entry('go', { expected_failure: 'another message entirely' })
  assert.throws(() => validateWaivers(file(entry('go'), other), PINS), /two waivers for go/)
  assert.throws(() => validateWaivers(file(other, entry('go')), PINS), /two waivers for go/)
})

test('an unknown language is refused', async () => {
  const { validateWaivers } = await waiverModule()
  assert.throws(() => validateWaivers(file(entry('go', { lang: 'python' })), PINS), /unknown language "python"/)
  assert.throws(() => validateWaivers(file(entry('go', { lang: 'constructor' })), PINS), /unknown language/)
  assert.throws(() => validateWaivers(file(entry('rust')), { go: PINS.go }), /unknown language "rust"/)
})

test('stale version: an entry that differs from the pin by any character is an error', async () => {
  const { validateWaivers } = await waiverModule()
  for (const version of [`${PINS.go}-rc.1`, PINS.go.slice(0, -1), `${PINS.go} `, ` ${PINS.go}`, PINS.go.toUpperCase()]) {
    assert.throws(() => validateWaivers(file(entry('go', { version })), PINS), /pinned version/, JSON.stringify(version))
  }
  assert.throws(() => validateWaivers(file(entry('rust', { version: '0.0.2-alpha' })), PINS), /pinned version/)
})

// --- the verdict ---

test('no entry: the verdict is the run\'s own result', async () => {
  for (const result of [passed, failed('integration-go', 'x')]) {
    assert.deepEqual(await judged(GO_CHAIN, [], result), result)
  }
})

test('correct message: the published run fails in the tested page with it, and passes as waived', async () => {
  const verdict = await judged(GO_CHAIN, [entry('go')], failed('integration-go', 'x\ngo client: unknown wire format\n'))
  assert.equal(verdict.ok, true)
  assert.equal(verdict.reason, '')
  assert.match(verdict.note, /waived/)
  assert.match(verdict.note, new RegExp(PINS.go))
  assert.match(verdict.note, /the go wire format changes in this pull request/)
})

test('unexpected success: the published run passes, so the waiver must go', async () => {
  const verdict = await judged(GO_CHAIN, [entry('go')], passed)
  assert.equal(verdict.ok, false)
  assert.match(verdict.reason, /the waiver is no longer needed; remove it/)
})

test('wrong message: the run fails with its real reason', async () => {
  const verdict = await judged(GO_CHAIN, [entry('go')], failed('integration-go', 'no such host'))
  assert.equal(verdict.ok, false)
  assert.match(verdict.reason, /integration-go\.md:9: exit 1/)
  assert.match(verdict.reason, /not waived/)
})

test('only a block that exited with an error is waived: not a timeout, not a wrong output', async () => {
  const output = 'go client: unknown wire format'
  for (const reason of ['the run exceeded its 1500 s budget', 'expected output line not found: done']) {
    const result = { ok: false, reason: `integration-go.md:9: ${reason}`, spec: 'integration-go', output }
    const verdict = await judged(GO_CHAIN, [entry('go')], result)
    assert.equal(verdict.ok, false, reason)
    assert.match(verdict.reason, /not waived: the block did not exit with an error/)
    assert.ok(verdict.reason.includes(reason), verdict.reason)
  }
})

test('a failure in a prerequisite page is never waived, even with the message', async () => {
  const output = 'go client: unknown wire format'
  const verdict = await judged(GO_CHAIN, [entry('go')], failed('deployment-docker-compose', output))
  assert.equal(verdict.ok, false)
  assert.match(verdict.reason, /not waived/)
})

test('a failure that is not a block of the tested page (a proof, a swap) is never waived', async () => {
  const verdict = await judged(GO_CHAIN, [entry('go')], { ok: false, reason: 'client proof failed: go client: unknown wire format' })
  assert.equal(verdict.ok, false)
  assert.match(verdict.reason, /client proof failed/)
})

test('a run against libs/ is never waived and never inverted', async () => {
  const output = 'go client: unknown wire format'
  for (const result of [passed, failed('integration-go', output)]) {
    assert.deepEqual(await judged(GO_CHAIN, [entry('go')], result, { localLibs: true }), result)
  }
})

// --- the prerequisite switch (D-29), one line each ---

test('D-29: no entry, no prerequisite is switched', async () => {
  assert.deepEqual(await switched(GO_CHAIN, []), [])
})

test('D-29: a go entry switches the hero project and not the tested one', async () => {
  assert.deepEqual(await switched(GO_CHAIN, [entry('go')]), ['deployment-docker-compose'])
  assert.deepEqual(await switched([HERO], [entry('go')]), [], 'the hero under test keeps the published client')
})

test('D-29: an entry for another language only leaves the Go hero project as committed', async () => {
  assert.deepEqual(await switched(GO_CHAIN, [entry('rust')]), [])
  assert.deepEqual(await switched(GO_CHAIN, [entry('js'), entry('rust')]), [])
})

test('D-29: with the go entry removed again, the hero project is not switched', async () => {
  assert.deepEqual(await switched(GO_CHAIN, [entry('go'), entry('rust')]), ['deployment-docker-compose'])
  assert.deepEqual(await switched(GO_CHAIN, [entry('rust')]), [])
})

test('D-29: a go entry whose version is not the pin is an error, and nothing is switched', async () => {
  await assert.rejects(switched(GO_CHAIN, [entry('go', { version: `${PINS.go}-rc.1` })]), /pinned version/)
})

// --- several languages ---

const rustOutput = 'rust client: unknown wire format'
const goOutput = 'go client: unknown wire format'

test('go and rust entries: the hero is switched, and the rust message decides the Rust run', async () => {
  const both = [entry('go'), entry('rust')]
  assert.deepEqual(await switched(RUST_CHAIN, both), ['deployment-docker-compose'])
  assert.equal((await judged(RUST_CHAIN, both, failed('integration-rust', rustOutput))).ok, true)
  assert.equal((await judged(RUST_CHAIN, both, failed('integration-rust', goOutput))).ok, false)
})

test('a rust entry alone: a failure in the hero page fails, even with the rust message', async () => {
  assert.deepEqual(await switched(RUST_CHAIN, [entry('rust')]), [])
  const verdict = await judged(RUST_CHAIN, [entry('rust')], failed('deployment-docker-compose', rustOutput))
  assert.equal(verdict.ok, false)
})

test('a go entry alone: the hero is switched and the Rust run\'s own result is the verdict', async () => {
  assert.deepEqual(await switched(RUST_CHAIN, [entry('go')]), ['deployment-docker-compose'])
  for (const result of [passed, failed('integration-rust', goOutput)]) {
    assert.deepEqual(await judged(RUST_CHAIN, [entry('go')], result), result)
  }
})

test('go, rust and js entries in any order give the same switches and verdicts', async () => {
  const [a, b, c] = [entry('go'), entry('rust'), entry('js')]
  const orders = [[a, b, c], [a, c, b], [b, a, c], [b, c, a], [c, a, b], [c, b, a]]
  const seen = new Set()
  for (const order of orders) {
    const out = []
    for (const chain of [GO_CHAIN, RUST_CHAIN, [HERO, example('integration-nextjs', 'js')]]) {
      out.push(await switched(chain, order))
      const tested = chain.at(-1)
      out.push(await judged(chain, order, failed(tested.name, `${tested.spec.client.lang} client: unknown wire format`)))
      out.push(await judged(chain, order, passed))
    }
    seen.add(JSON.stringify(out))
  }
  assert.equal(seen.size, 1)
})

// --- the real runner ---

const block = (...commands) => ['```sh', 'cd ~', '# Requires: none', ...commands, '```', ''].join('\n')
const done = ['```text', 'done', '```', ''].join('\n')
const WRITE_PROJECT = (dir) => `mkdir -p ${dir} && printf m > ${dir}/go.mod && printf s > ${dir}/main.go && printf d > ${dir}/Dockerfile`
const MESSAGE = 'go client: unknown wire format'

/** A directory of fixture specs `hero` (optional) and `fixture`, and a waiver file. */
async function fixtureChain({ hero, tested, testedClient = true, waivers, timeout = 60 }) {
  const dir = await mkdtemp(path.join(os.tmpdir(), 'gaia-waiver-'))
  const add = async (name, page, after, client, seconds = 60) => {
    await writeFile(path.join(dir, `${name}.md`), page)
    const clientYaml = client ? `client: { lang: go, dir: ${client} }\n` : ''
    await writeFile(
      path.join(dir, `${name}.yaml`),
      `source: ${path.join(dir, `${name}.md`)}\nenv: dir\nafter: [${after}]\nteardown: ""\ntimeout_seconds: ${seconds}\n${clientYaml}`
    )
  }
  if (hero) await add('hero', hero.page, '', hero.client)
  await add('fixture', tested, hero ? 'hero' : '', testedClient ? '~/example' : undefined, timeout)
  const waiverFile = path.join(dir, 'waivers.txt')
  // JSON is YAML.
  await writeFile(waiverFile, JSON.stringify(file(...waivers)))
  return { dir, waiverFile }
}

const failingPage = (message) => block(`echo "${message}" >&2`, 'exit 1') + block('echo done') + done
const passingPage = block('echo done') + done

async function withChain(options, check) {
  const fixture = await fixtureChain(options)
  try {
    await check(fixture)
  } finally {
    await rm(fixture.dir, { recursive: true, force: true })
  }
}

const cli = ({ dir, waiverFile }, ...extra) =>
  spawnSync(process.execPath, [RUN_GUIDE, 'fixture', '--specs-dir', dir, '--waivers', waiverFile, ...extra], { encoding: 'utf8' })

const realEntry = async (over) => ({ ...entry('go', { version: await RECIPES.go.pin(REPO_ROOT) }), ...over })

test('runner: correct message passes as waived, and the log gives the version and the reason', async () => {
  const waiver = await realEntry()
  await withChain({ hero: { page: passingPage }, tested: failingPage(MESSAGE), waivers: [waiver] }, async (fixture) => {
    const run = cli(fixture)
    assert.equal(run.status, 0, run.stdout + run.stderr)
    assert.match(run.stdout, /PASS fixture\n$/)
    assert.match(run.stdout, /waived/)
    assert.ok(run.stdout.includes(waiver.version))
    assert.ok(run.stdout.includes(waiver.reason))
  })
})

test('runner: wrong message, and a failure in the prerequisite page, both fail', async () => {
  const waivers = [await realEntry()]
  await withChain({ hero: { page: passingPage }, tested: failingPage('no such host'), waivers }, async (fixture) => {
    const run = cli(fixture)
    assert.equal(run.status, 1)
    assert.match(run.stdout, /FAIL fixture: .*not waived/)
  })
  await withChain({ hero: { page: failingPage(MESSAGE) }, tested: passingPage, waivers }, async (fixture) => {
    const run = cli(fixture)
    assert.equal(run.status, 1)
    assert.match(run.stdout, /FAIL fixture: .*not waived/)
  })
})

test('runner: the message followed by a timeout or a wrong output is not waived', async () => {
  const waivers = [await realEntry()]
  const hangs = block(`echo "${MESSAGE}" >&2`, 'sleep 60') + block('echo done') + done
  const wrong = block(`echo "${MESSAGE}"`) + done
  for (const [tested, timeout, reason] of [
    [hangs, 2, /exceeded its 2 s budget/],
    [wrong, 60, /expected output line not found/]
  ]) {
    await withChain({ tested, waivers, timeout }, async (fixture) => {
      const run = cli(fixture)
      assert.equal(run.status, 1, run.stdout + run.stderr)
      assert.match(run.stdout, /FAIL fixture: .*not waived: the block did not exit with an error/)
      assert.match(run.stdout, reason)
    })
  }
})

test('runner: a stale waiver fails before any block runs, with either client', async () => {
  const waivers = [await realEntry({ version: 'v0.0.0-20200101000000-000000000000' })]
  await withChain({ tested: failingPage(MESSAGE), waivers }, async (fixture) => {
    for (const extra of [[], ['--local-libs']]) {
      const run = cli(fixture, ...extra)
      assert.equal(run.status, 1)
      assert.match(run.stdout, /FAIL fixture: .*pinned version/)
      assert.doesNotMatch(run.stdout, /block 1\//)
    }
  })
})

test('runner: a waiver is not consulted for the verdict of a run against libs/', async () => {
  const waivers = [await realEntry()]
  await withChain({ tested: failingPage(MESSAGE), waivers }, async (fixture) => {
    const run = cli(fixture, '--local-libs')
    assert.equal(run.status, 1)
    assert.doesNotMatch(run.stdout, /waived for/)
  })
})

function fakeClients(events) {
  return {
    go: {
      files: ['go.mod', 'main.go', 'Dockerfile'],
      pin: async () => PINS.go,
      swap: async (dir) => {
        events.push(`swap ${path.basename(dir)}`)
        await writeFile(path.join(dir, 'swapped'), 'x')
        return 'swapped to libs/go'
      },
      proof: async (dir) => {
        events.push(`proof ${path.basename(dir)}`)
        const source = existsSync(path.join(dir, 'swapped')) ? 'local' : 'published'
        return { source, version: PINS.go, evidence: source }
      }
    }
  }
}

const HERO_PAGE = block(WRITE_PROJECT('app')) + block('echo done') + done
const heroFixture = { page: HERO_PAGE, client: '~/app' }

async function runFixture(fixture, { localLibs = false } = {}) {
  const events = []
  const lines = []
  const result = await runner.runGuide('fixture', {
    guidesDir: fixture.dir,
    waiverFile: fixture.waiverFile,
    localLibs,
    clients: fakeClients(events),
    log: (line) => lines.push(line)
  })
  return { events, result, log: lines.join('\n') }
}

test('runner: under a go waiver the hero is switched, the tested project is not, in both kinds of run', async () => {
  const waivers = [entry('go')]
  const tested = block(WRITE_PROJECT('example')) + block(`echo "${MESSAGE}"`, 'exit 1') + block('echo done') + done
  await withChain({ hero: heroFixture, tested, waivers }, async (fixture) => {
    const asCommitted = await runFixture(fixture)
    assert.deepEqual(asCommitted.result, { ok: true, reason: '' })
    assert.deepEqual(asCommitted.events, ['swap app'])
    assert.match(asCommitted.log, /app.*D-29|D-29.*app/)
    const swapped = await runFixture(fixture, { localLibs: true })
    assert.equal(swapped.result.ok, false, 'a run against libs/ is not waived')
    assert.deepEqual(swapped.events, ['swap app', 'swap example'])
  })
})

test('runner: without a waiver the hero keeps the published client', async () => {
  await withChain({ hero: heroFixture, tested: block(WRITE_PROJECT('example')) + block('echo done') + done, waivers: [] }, async (fixture) => {
    const { events, result } = await runFixture(fixture)
    assert.deepEqual(result, { ok: true, reason: '' })
    assert.deepEqual(events, ['proof example'])
  })
})

test('runner: unexpected success fails and asks for the waiver to be removed', async () => {
  await withChain({ tested: block(WRITE_PROJECT('example')) + block('echo done') + done, waivers: [entry('go')] }, async (fixture) => {
    const { result } = await runFixture(fixture)
    assert.equal(result.ok, false)
    assert.match(result.reason, /the waiver is no longer needed; remove it/)
  })
})

test('runner: a go waiver switches the hero of a spec that has no client of its own', async () => {
  await withChain({ hero: heroFixture, tested: passingPage, testedClient: false, waivers: [entry('go')] }, async (fixture) => {
    const { events, result } = await runFixture(fixture)
    assert.deepEqual(result, { ok: true, reason: '' })
    assert.deepEqual(events, ['swap app'])
  })
})

test('runner: a stale waiver stops the run before anything is switched', async () => {
  const waivers = [entry('go', { version: `${PINS.go}-rc.1` })]
  await withChain({ hero: heroFixture, tested: passingPage, waivers }, async (fixture) => {
    const { events, result } = await runFixture(fixture)
    assert.equal(result.ok, false)
    assert.match(result.reason, /pinned version/)
    assert.deepEqual(events, [])
  })
})
