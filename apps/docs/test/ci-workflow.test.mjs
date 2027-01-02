// D-05: every reference integration runs, with both clients, on every push and
// pull request CI handles. These tests read .github/workflows/ci.yml and refuse
// whatever could skip a run or turn a red one green. The rules hold today, so
// each is also tried on a copy of the workflow that breaks it.
//
// The runs build from the committed generated files, so the `proto-drift` job
// (those files match their .proto) is held to the same rules.
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { readFile, mkdtemp, rm, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { parse as parseYaml } from 'yaml'
import { loadSpecs } from '../scripts/run-guide.mjs'

const APP_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const RUN_GUIDE = path.join(APP_DIR, 'scripts', 'run-guide.mjs')
const WORKFLOW = path.resolve(APP_DIR, '..', '..', '.github', 'workflows', 'ci.yml')

const JOBS = ['guides-list', 'guides']
const MATRIX = '${{ fromJSON(needs.guides-list.outputs.matrix) }}'
// The one step allowed a condition: it installs a toolchain, it does not run a guide.
const isRustSetup = (step) => step.uses?.startsWith('dtolnay/rust-toolchain@') && step.if === "matrix.lang == 'rust'"

/** What in the triggers could keep the workflow from running for a change. */
function triggerProblems(workflow) {
  const problems = []
  for (const event of ['push', 'pull_request']) {
    if (!(event in (workflow.on ?? {}))) problems.push(`on: no ${event} trigger`)
    for (const filter of ['paths', 'paths-ignore']) {
      if (workflow.on?.[event]?.[filter] !== undefined) problems.push(`on.${event}: has ${filter}`)
    }
  }
  return problems
}

/** What in a parsed workflow could let a guide run be skipped or ignored. */
function workflowProblems(workflow) {
  const problems = triggerProblems(workflow)
  for (const name of JOBS) {
    const job = workflow.jobs?.[name]
    if (!job) {
      problems.push(`jobs.${name}: missing`)
      continue
    }
    for (const key of ['if', 'continue-on-error']) {
      if (job[key] !== undefined) problems.push(`jobs.${name}: has ${key}`)
    }
    for (const step of job.steps ?? []) {
      const label = `jobs.${name} step ${step.name ?? step.uses}`
      if (step['continue-on-error'] !== undefined) problems.push(`${label}: has continue-on-error`)
      if (step.if !== undefined && !isRustSetup(step)) problems.push(`${label}: has if`)
    }
  }
  // A skipped dependency skips its dependents.
  if (workflow.jobs?.['guides-list']?.needs !== undefined) problems.push('jobs.guides-list: has needs')
  if (workflow.jobs?.guides?.needs !== 'guides-list') problems.push('jobs.guides: needs is not guides-list alone')

  const strategy = workflow.jobs?.guides?.strategy
  if (strategy?.['fail-fast'] !== false) problems.push('jobs.guides: fail-fast is not false')
  if (strategy?.matrix?.exclude !== undefined) problems.push('jobs.guides: the matrix has exclude')
  if (strategy?.matrix !== MATRIX) problems.push('jobs.guides: the matrix is not the listed one')

  const list = (workflow.jobs?.['guides-list']?.steps ?? []).find((s) => s.run?.includes('run-guide.mjs'))
  if (!list?.run.includes('--matrix --json')) problems.push('jobs.guides-list: does not list the runs with --matrix --json')
  const run = (workflow.jobs?.guides?.steps ?? []).find((s) => s.run?.includes('run-guide.mjs'))
  for (const [variable, value] of [['GUIDE', '${{ matrix.guide }}'], ['CLIENT', '${{ matrix.client }}']]) {
    if (run?.env?.[variable] !== value) problems.push(`jobs.guides: the run step does not pass ${variable}`)
    if (!run?.run.includes(`"$${variable}"`)) problems.push(`jobs.guides: the run step does not use "$${variable}"`)
  }
  if (!run?.run.includes('--local-libs')) problems.push('jobs.guides: the run step never passes --local-libs')

  // A matrix value in a script body is script injection (T-04-18).
  for (const [name, job] of Object.entries(workflow.jobs ?? {})) {
    for (const step of job.steps ?? []) {
      if (/\$\{\{[^}]*matrix\./.test(step.run ?? '')) problems.push(`jobs.${name}: a matrix expression inside run`)
    }
  }
  return problems
}

const readWorkflow = async () => parseYaml(await readFile(WORKFLOW, 'utf8'))

test('nothing in ci.yml can skip or ignore a guide run', async () => {
  assert.deepEqual(workflowProblems(await readWorkflow()), [])
})

const runStep = (w) => w.jobs.guides.steps.find((s) => s.run?.includes('run-guide.mjs'))

// One break of each rule; the helper must find it.
const MUTATIONS = {
  'a paths filter on push': [(w) => (w.on.push.paths = ['apps/**']), /on\.push: has paths$/],
  'a paths-ignore filter on pull_request': [(w) => (w.on.pull_request['paths-ignore'] = ['**.md']), /on\.pull_request: has paths-ignore/],
  'no push trigger': [(w) => delete w.on.push, /no push trigger/],
  'no pull_request trigger': [(w) => delete w.on.pull_request, /no pull_request trigger/],
  'a condition on guides': [(w) => (w.jobs.guides.if = "github.event_name == 'push'"), /jobs\.guides: has if/],
  'a condition on guides-list': [(w) => (w.jobs['guides-list'].if = 'false'), /jobs\.guides-list: has if/],
  'continue-on-error on guides': [(w) => (w.jobs.guides['continue-on-error'] = true), /jobs\.guides: has continue-on-error/],
  'continue-on-error on guides-list': [(w) => (w.jobs['guides-list']['continue-on-error'] = true), /guides-list: has continue-on-error/],
  'a condition on the run step': [(w) => (runStep(w).if = "matrix.client != 'local'"), /Run the guide: has if/],
  'continue-on-error on the run step': [(w) => (runStep(w)['continue-on-error'] = true), /Run the guide: has continue-on-error/],
  'a needs on guides-list': [(w) => (w.jobs['guides-list'].needs = 'test'), /guides-list: has needs/],
  'a second needs on guides': [(w) => (w.jobs.guides.needs = ['guides-list', 'test']), /needs is not guides-list/],
  'an exclude in the matrix': [(w) => (w.jobs.guides.strategy.matrix = { include: [], exclude: [{ client: 'local' }] }), /has exclude/],
  'a hand-written matrix': [(w) => (w.jobs.guides.strategy.matrix = { guide: ['quickstart'] }), /not the listed one/],
  'fail-fast': [(w) => (w.jobs.guides.strategy['fail-fast'] = true), /fail-fast/],
  'no GUIDE variable': [(w) => delete runStep(w).env.GUIDE, /does not pass GUIDE/],
  'no CLIENT variable': [(w) => delete runStep(w).env.CLIENT, /does not pass CLIENT/],
  'no --local-libs': [(w) => (runStep(w).run = runStep(w).run.replace('--local-libs', '')), /never passes --local-libs/],
  'a matrix expression in a script': [(w) => (runStep(w).run += '\necho ${{ matrix.guide }}'), /matrix expression inside run/],
  'the old spec list': [
    (w) => (w.jobs['guides-list'].steps.find((s) => s.run?.includes('run-guide.mjs')).run = 'node apps/docs/scripts/run-guide.mjs --list --json'),
    /--matrix --json/
  ]
}

test('each rule finds the workflow that breaks it', async (t) => {
  for (const [name, [mutate, expected]] of Object.entries(MUTATIONS)) {
    await t.test(name, async () => {
      const workflow = await readWorkflow()
      mutate(workflow)
      const problems = workflowProblems(workflow)
      assert.ok(problems.some((p) => expected.test(p)), `${name}: ${JSON.stringify(problems)}`)
    })
  }
})

const DRIFT_SCRIPT = path.resolve(APP_DIR, '..', '..', 'scripts', 'check-proto-drift.sh')

/** The generator versions the gate accepts, read from the script itself. */
async function pinnedTools() {
  const text = await readFile(DRIFT_SCRIPT, 'utf8')
  const read = (name) => {
    const found = text.match(new RegExp(`^${name}=(\\S+)$`, 'm'))
    assert.ok(found, `check-proto-drift.sh has no ${name}= line`)
    return found[1]
  }
  return { protoc: read('PROTOC_VERSION'), go: read('PROTOC_GEN_GO_VERSION'), grpc: read('PROTOC_GEN_GO_GRPC_VERSION') }
}

/** What in a parsed workflow could let a stale generated file pass. */
function protoDriftProblems(workflow, pins) {
  const job = workflow.jobs?.['proto-drift']
  if (!job) return ['jobs.proto-drift: missing']
  const problems = []
  const steps = job.steps ?? []
  for (const key of ['if', 'continue-on-error', 'needs']) {
    if (job[key] !== undefined) problems.push(`jobs.proto-drift: has ${key}`)
  }
  for (const step of steps) {
    for (const key of ['if', 'continue-on-error']) {
      if (step[key] !== undefined) problems.push(`jobs.proto-drift step ${step.name ?? step.uses}: has ${key}`)
    }
  }
  if (JSON.stringify(job.permissions) !== '{"contents":"read"}') problems.push('jobs.proto-drift: permissions are not contents: read')

  const gate = steps.findIndex((s) => s.run?.trim() === 'make proto-check-drift')
  if (gate === -1) problems.push('jobs.proto-drift: does not run make proto-check-drift')
  const scripts = steps.map((s) => s.run ?? '').join('\n')
  if (/apt-get|apt install/.test(scripts)) problems.push('jobs.proto-drift: installs a packaged protoc')
  if (scripts.includes('@latest')) problems.push('jobs.proto-drift: installs a tool at @latest')

  // T-04-28: a fixed release archive, its checksum checked before it is unpacked.
  const protoc = steps.find((s) => s.run?.includes('unzip'))
  if (protoc?.env?.PROTOC_VERSION !== pins.protoc) problems.push(`jobs.proto-drift: protoc is not ${pins.protoc}`)
  if (!/^[0-9a-f]{64}$/.test(protoc?.env?.PROTOC_SHA256 ?? '')) problems.push('jobs.proto-drift: no protoc SHA-256')
  if (!protoc?.run.includes('releases/download/v${PROTOC_VERSION}/')) problems.push('jobs.proto-drift: protoc is not from its release')
  const checked = protoc?.run.search(/\$PROTOC_SHA256 [^\n]*\| sha256sum -c/) ?? -1
  if (checked === -1 || checked > protoc.run.indexOf('unzip')) {
    problems.push('jobs.proto-drift: the archive is unpacked without its checksum being checked first')
  }

  for (const [plugin, version] of [
    ['google.golang.org/protobuf/cmd/protoc-gen-go', pins.go],
    ['google.golang.org/grpc/cmd/protoc-gen-go-grpc', `v${pins.grpc}`]
  ]) {
    if (!scripts.includes(`go install ${plugin}@${version}\n`)) problems.push(`jobs.proto-drift: ${plugin} is not ${version}`)
  }
  if (!steps.some((s) => s.uses === 'dtolnay/rust-toolchain@stable')) problems.push('jobs.proto-drift: no stable Rust')
  // T-04-SC: the Rust generator is built from the committed lock file, or not at all.
  const locked = steps.findIndex((s) => s.run?.includes('cargo fetch --locked'))
  if (locked === -1 || locked > gate) problems.push('jobs.proto-drift: does not fetch the locked crates before the gate')
  return problems
}

test('the proto drift job regenerates with pinned tools and nothing can skip it', async () => {
  assert.deepEqual(protoDriftProblems(await readWorkflow(), await pinnedTools()), [])
})

const step = (w, pattern) => w.jobs['proto-drift'].steps.find((s) => pattern.test(s.run ?? s.uses ?? ''))
const editRun = (w, pattern, from, to) => {
  const found = step(w, pattern)
  found.run = found.run.replace(from, to)
}

const DRIFT_MUTATIONS = {
  'no job': [(w) => delete w.jobs['proto-drift'], /proto-drift: missing/],
  'a condition on the job': [(w) => (w.jobs['proto-drift'].if = "github.event_name == 'push'"), /proto-drift: has if/],
  'continue-on-error on the job': [(w) => (w.jobs['proto-drift']['continue-on-error'] = true), /proto-drift: has continue-on-error/],
  'a needs': [(w) => (w.jobs['proto-drift'].needs = 'test'), /proto-drift: has needs/],
  'a condition on the gate step': [(w) => (step(w, /proto-check-drift/).if = 'false'), /has if/],
  'a write permission': [(w) => (w.jobs['proto-drift'].permissions.contents = 'write'), /permissions/],
  'the gate result ignored': [(w) => editRun(w, /proto-check-drift/, 'proto-check-drift', 'proto-check-drift || true'), /does not run make/],
  'no gate': [(w) => editRun(w, /proto-check-drift/, 'proto-check-drift', 'proto-generate'), /does not run make/],
  'a packaged protoc': [(w) => editRun(w, /unzip/, 'unzip', 'sudo apt-get install -y protobuf-compiler\nunzip'), /packaged protoc/],
  'a plugin at latest': [(w) => editRun(w, /go install/, /@v[0-9.]+/, '@latest'), /@latest/],
  'another protoc': [(w) => (step(w, /unzip/).env.PROTOC_VERSION = '30.0'), /protoc is not 29\.3/],
  'no checksum': [(w) => delete step(w, /unzip/).env.PROTOC_SHA256, /no protoc SHA-256/],
  'no checksum check': [(w) => editRun(w, /unzip/, 'sha256sum -c', 'cat'), /without its checksum/],
  'no stable Rust': [(w) => (w.jobs['proto-drift'].steps = w.jobs['proto-drift'].steps.filter((s) => !s.uses?.includes('rust-toolchain'))), /no stable Rust/],
  'an unlocked fetch': [(w) => editRun(w, /cargo fetch/, '--locked', ''), /locked crates/]
}

test('each proto drift rule finds the workflow that breaks it', async (t) => {
  const pins = await pinnedTools()
  for (const [name, [mutate, expected]] of Object.entries(DRIFT_MUTATIONS)) {
    await t.test(name, async () => {
      const workflow = await readWorkflow()
      mutate(workflow)
      const problems = protoDriftProblems(workflow, pins)
      assert.ok(problems.some((p) => expected.test(p)), `${name}: ${JSON.stringify(problems)}`)
    })
  }
})

// The reference services' own tests and the Rust and JavaScript clients'. The
// guide runs build and start the services but run none of these; the Go ones run
// in the `test` job.
const EXAMPLE_TESTS = [
  ['examples/rust-actix', 'cargo test --locked'],
  ['examples/nextjs', 'npm ci --ignore-scripts'],
  ['examples/nextjs', 'npm test'],
  ['libs/rust', 'cargo test --locked'],
  ['libs/js', 'npm ci --ignore-scripts'],
  ['libs/js', 'npm test'],
  ['libs/rust', 'cargo test --locked --features gaiatest']
]

/** What in a parsed workflow could let an example's tests be skipped or ignored. */
function exampleTestProblems(workflow) {
  const job = workflow.jobs?.['example-tests']
  if (!job) return ['jobs.example-tests: missing']
  const problems = triggerProblems(workflow)
  const steps = job.steps ?? []
  for (const key of ['if', 'continue-on-error', 'needs']) {
    if (job[key] !== undefined) problems.push(`jobs.example-tests: has ${key}`)
  }
  for (const step of steps) {
    for (const key of ['if', 'continue-on-error']) {
      if (step[key] !== undefined) problems.push(`jobs.example-tests step ${step.name ?? step.uses}: has ${key}`)
    }
  }
  if (JSON.stringify(job.permissions) !== '{"contents":"read"}') problems.push('jobs.example-tests: permissions are not contents: read')
  if (!steps.some((s) => s.uses === 'dtolnay/rust-toolchain@stable')) problems.push('jobs.example-tests: no stable Rust')
  const node = steps.find((s) => s.uses === 'actions/setup-node@v6')
  if (node?.with?.['node-version'] !== '24') problems.push('jobs.example-tests: no Node 24')

  // The whole script of a step, so that `|| true` or a narrower test run is refused.
  const at = EXAMPLE_TESTS.map(([directory, command]) =>
    steps.findIndex((s) => s['working-directory'] === directory && s.run?.trim() === command)
  )
  for (const [i, [directory, command]] of EXAMPLE_TESTS.entries()) {
    if (at[i] === -1) problems.push(`jobs.example-tests: does not run ${command} in ${directory}`)
  }
  // Without the binary the tests of the clients' test servers fail instead of being skipped.
  const gaia = steps.findIndex((s) => s.run?.includes('GAIA_BIN=$RUNNER_TEMP/gaia" >> "$GITHUB_ENV"'))
  if (gaia === -1 || gaia > at[5] || gaia > at[6]) problems.push('jobs.example-tests: does not build gaia before the client tests')
  if (at[1] > at[2]) problems.push('jobs.example-tests: tests the Next.js app before installing its dependencies')
  if (at[4] > at[5]) problems.push('jobs.example-tests: tests the JavaScript client before installing its dependencies')
  return problems
}

test('CI runs the client libraries’ and the reference apps’ own tests and nothing can skip them', async () => {
  assert.deepEqual(exampleTestProblems(await readWorkflow()), [])
})

const exampleStep = (w, command) => w.jobs['example-tests'].steps.find((s) => s.run?.trim() === command)
const without = (w, pattern) => (w.jobs['example-tests'].steps = w.jobs['example-tests'].steps.filter((s) => !pattern.test(s.run ?? s.uses)))
const inFolder = (w, directory) => w.jobs['example-tests'].steps.filter((s) => s['working-directory'] === directory)

const EXAMPLE_MUTATIONS = {
  'no job': [(w) => delete w.jobs['example-tests'], /example-tests: missing/],
  'a paths filter on push': [(w) => (w.on.push.paths = ['examples/**']), /on\.push: has paths$/],
  'a paths-ignore filter on pull_request': [(w) => (w.on.pull_request['paths-ignore'] = ['**.md']), /has paths-ignore/],
  'no pull_request trigger': [(w) => delete w.on.pull_request, /no pull_request trigger/],
  'a condition on the job': [(w) => (w.jobs['example-tests'].if = "github.event_name == 'push'"), /example-tests: has if/],
  'continue-on-error on the job': [(w) => (w.jobs['example-tests']['continue-on-error'] = true), /example-tests: has continue-on-error/],
  'a needs': [(w) => (w.jobs['example-tests'].needs = 'test'), /example-tests: has needs/],
  'no gaia for the test servers': [
    (w) => (w.jobs['example-tests'].steps = w.jobs['example-tests'].steps.filter((s) => !s.run?.includes('GAIA_BIN='))),
    /does not build gaia before the client tests/
  ],
  'a condition on the Rust tests': [(w) => (exampleStep(w, 'cargo test --locked').if = 'false'), /has if/],
  'the Next.js result ignored': [(w) => (inFolder(w, 'examples/nextjs').at(-1)['continue-on-error'] = true), /has continue-on-error/],
  'a write permission': [(w) => (w.jobs['example-tests'].permissions.contents = 'write'), /permissions/],
  'no Rust tests': [(w) => without(w, /cargo test/), /does not run cargo test --locked/],
  'no Rust client tests': [
    (w) => (w.jobs['example-tests'].steps = w.jobs['example-tests'].steps.filter((s) => s['working-directory'] !== 'libs/rust')),
    /does not run cargo test --locked in libs\/rust$/
  ],
  'the Rust client tests moved to another folder': [
    (w) => inFolder(w, 'libs/rust').forEach((s) => (s['working-directory'] = 'libs/go')),
    /does not run cargo test --locked in libs\/rust$/
  ],
  'no Next.js tests': [(w) => without(w, /npm test/), /does not run npm test/],
  'no install': [(w) => without(w, /npm ci/), /does not run npm ci/],
  'an unlocked cargo test': [(w) => (exampleStep(w, 'cargo test --locked').run = 'cargo test'), /does not run cargo test --locked/],
  'the Rust result ignored': [(w) => (exampleStep(w, 'cargo test --locked').run += ' || true'), /does not run cargo test/],
  'install scripts enabled': [(w) => (inFolder(w, 'examples/nextjs')[0].run = 'npm ci'), /does not run npm ci --ignore-scripts in examples\/nextjs$/],
  'the wrong folder': [(w) => (inFolder(w, 'examples/nextjs').at(-1)['working-directory'] = 'proto'), /does not run npm test in examples\/nextjs$/],
  'no JavaScript client tests': [
    (w) => (w.jobs['example-tests'].steps = w.jobs['example-tests'].steps.filter((s) => s['working-directory'] !== 'libs/js')),
    /does not run npm test in libs\/js$/
  ],
  'the JavaScript client tests moved to another folder': [
    (w) => inFolder(w, 'libs/js').forEach((s) => (s['working-directory'] = 'libs/go')),
    /does not run npm test in libs\/js$/
  ],
  'a condition on the JavaScript client tests': [(w) => (inFolder(w, 'libs/js').at(-1).if = 'false'), /has if$/],
  'the JavaScript result ignored': [(w) => (inFolder(w, 'libs/js').at(-1).run += ' || true'), /does not run npm test in libs\/js$/],
  'JavaScript install scripts enabled': [
    (w) => (inFolder(w, 'libs/js')[0].run = 'npm ci'),
    /does not run npm ci --ignore-scripts in libs\/js$/
  ],
  'the JavaScript tests before the install': [(w) => w.jobs['example-tests'].steps.reverse(), /tests the JavaScript client before/],
  'the tests before the install': [(w) => w.jobs['example-tests'].steps.reverse(), /before installing/],
  'no stable Rust': [(w) => without(w, /rust-toolchain/), /no stable Rust/],
  'another Node': [(w) => (w.jobs['example-tests'].steps.find((s) => s.uses?.includes('setup-node')).with['node-version'] = '20'), /no Node 24/]
}

test('each example test rule finds the workflow that breaks it', async (t) => {
  for (const [name, [mutate, expected]] of Object.entries(EXAMPLE_MUTATIONS)) {
    await t.test(name, async () => {
      const workflow = await readWorkflow()
      mutate(workflow)
      const problems = exampleTestProblems(workflow)
      assert.ok(problems.some((p) => expected.test(p)), `${name}: ${JSON.stringify(problems)}`)
    })
  }
})

// The docs generator's tests read libs/ and apps/docs, which are outside its Go
// module, so the Go test cache does not see them change and can repeat a pass.
const DOCGEN_TESTS = 'cd apps/gaia && go test -count=1 ./internal/docgen/...'

function docgenTestProblems(workflow) {
  const job = workflow.jobs?.test
  const step = job?.steps?.find((s) => s.run?.trim() === DOCGEN_TESTS)
  if (!step) return ['jobs.test: does not run the docs generator tests without the cache']
  const skips = ['if', 'continue-on-error'].filter((key) => job[key] !== undefined || step[key] !== undefined)
  return skips.map((key) => `jobs.test: the docs generator tests have ${key}`)
}

test('CI runs the docs generator tests without the test cache', async (t) => {
  assert.deepEqual(docgenTestProblems(await readWorkflow()), [])
  const docgenStep = (w) => w.jobs.test.steps.find((s) => s.run?.trim() === DOCGEN_TESTS)
  for (const [name, mutate] of Object.entries({
    'the cache allowed': (w) => (docgenStep(w).run = DOCGEN_TESTS.replace(' -count=1', '')),
    'a condition on the step': (w) => (docgenStep(w).if = 'false'),
    'the result ignored': (w) => (docgenStep(w).run += ' || true')
  })) {
    await t.test(name, async () => {
      const workflow = await readWorkflow()
      mutate(workflow)
      assert.notDeepEqual(docgenTestProblems(workflow), [])
    })
  }
})

// D-18: the skill versions are compared with the pull request base, and on a
// push with the commit before it, because an administrator can bypass the pull
// request.
const NEW_BRANCH = '0'.repeat(40)
const SKILL_CHECKS = [
  {
    event: 'pull_request',
    condition: "github.event_name == 'pull_request'",
    env: { BASE_REF: '${{ github.base_ref }}' },
    run: 'npm run skills:check-base -- "origin/$BASE_REF"'
  },
  {
    event: 'push',
    condition: "github.event_name == 'push'",
    env: { BEFORE: '${{ github.event.before }}', DEFAULT_BRANCH: '${{ github.event.repository.default_branch }}' },
    // The first push of a new branch has no commit before it.
    run: [
      `if [ "$BEFORE" = "${NEW_BRANCH}" ]; then`,
      '  BEFORE="origin/$DEFAULT_BRANCH"',
      'fi',
      'npm run skills:check-base -- "$BEFORE"'
    ].join('\n')
  }
]

/** What in a parsed workflow could let a skill change pass unchecked. */
function skillCheckProblems(workflow) {
  const job = workflow.jobs?.['docs-site']
  if (!job) return ['jobs.docs-site: missing']
  const problems = triggerProblems(workflow)
  for (const key of ['if', 'continue-on-error', 'needs']) {
    if (job[key] !== undefined) problems.push(`jobs.docs-site: has ${key}`)
  }
  const steps = job.steps ?? []
  for (const step of steps) {
    if (step['continue-on-error'] !== undefined) problems.push(`jobs.docs-site step ${step.name ?? step.uses}: has continue-on-error`)
  }
  // Without the history the base commit is not there.
  if (steps.find((s) => s.uses?.startsWith('actions/checkout@'))?.with?.['fetch-depth'] !== 0) {
    problems.push('jobs.docs-site: the checkout does not fetch the history')
  }
  const install = steps.findIndex((s) => s.run?.trim() === 'npm ci --ignore-scripts')
  for (const { event, condition, env, run } of SKILL_CHECKS) {
    const at = steps.findIndex((s) => s.run?.trim() === run)
    if (at === -1) {
      problems.push(`jobs.docs-site: no skill version check on ${event}`)
      continue
    }
    const step = steps[at]
    if (step.if !== condition) problems.push(`jobs.docs-site: the skill version check on ${event} does not run if ${condition}`)
    if (step['working-directory'] !== 'apps/docs') problems.push(`jobs.docs-site: the skill version check on ${event} is not in apps/docs`)
    for (const [variable, value] of Object.entries(env)) {
      if (step.env?.[variable] !== value) problems.push(`jobs.docs-site: the skill version check on ${event} does not pass ${variable}`)
    }
    if (install === -1 || at < install) problems.push(`jobs.docs-site: the skill version check on ${event} runs before the install`)
  }
  return problems
}

test('CI compares the skill versions with the base of a pull request and of a push', async () => {
  assert.deepEqual(skillCheckProblems(await readWorkflow()), [])
  const manifest = JSON.parse(await readFile(path.join(APP_DIR, 'package.json'), 'utf8'))
  assert.equal(manifest.scripts['skills:check-base'], 'node scripts/check-skill-versions.mjs --base')
})

const skillStep = (w, event) => w.jobs['docs-site'].steps.find((s) => s.run?.includes('skills:check-base') && s.if?.includes(`'${event}'`))
const dropStep = (w, event) => (w.jobs['docs-site'].steps = w.jobs['docs-site'].steps.filter((s) => s !== skillStep(w, event)))

const SKILL_CHECK_MUTATIONS = {
  'no pull request step': [(w) => dropStep(w, 'pull_request'), /no skill version check on pull_request/],
  'no push step': [(w) => dropStep(w, 'push'), /no skill version check on push/],
  'no push trigger': [(w) => delete w.on.push, /no push trigger/],
  'a paths filter': [(w) => (w.on.pull_request.paths = ['apps/**']), /has paths$/],
  'a condition on the job': [(w) => (w.jobs['docs-site'].if = 'false'), /docs-site: has if/],
  'the result ignored': [(w) => (skillStep(w, 'push').run += ' || true'), /no skill version check on push/],
  'continue-on-error': [(w) => (skillStep(w, 'pull_request')['continue-on-error'] = true), /has continue-on-error/],
  'the conditions swapped': [
    (w) => {
      const [pr, push] = [skillStep(w, 'pull_request'), skillStep(w, 'push')]
      ;[pr.if, push.if] = [push.if, pr.if]
    },
    /does not run if/
  ],
  'a narrower condition': [(w) => (skillStep(w, 'push').if += " && github.ref == 'refs/heads/develop'"), /does not run if/],
  'a ref pasted into the script': [
    (w) => (skillStep(w, 'push').run = 'npm run skills:check-base -- "${{ github.event.before }}"'),
    /no skill version check on push/
  ],
  'another base for the push': [(w) => (skillStep(w, 'push').env.BEFORE = 'HEAD'), /does not pass BEFORE/],
  'no history': [(w) => delete w.jobs['docs-site'].steps[0].with['fetch-depth'], /does not fetch the history/],
  'the checks before the install': [(w) => w.jobs['docs-site'].steps.reverse(), /before the install/]
}

test('each skill version rule finds the workflow that breaks it', async (t) => {
  for (const [name, [mutate, expected]] of Object.entries(SKILL_CHECK_MUTATIONS)) {
    await t.test(name, async () => {
      const workflow = await readWorkflow()
      mutate(workflow)
      const problems = skillCheckProblems(workflow)
      assert.ok(problems.some((p) => expected.test(p)), `${name}: ${JSON.stringify(problems)}`)
    })
  }
})

// D-16: the search box of the built container is tried in a browser on every
// push and pull request, by the step after the site itself is checked.
const SERVED_CHECK = 'node apps/docs/scripts/verify-site.mjs http://127.0.0.1:8080'
const SEARCH_CHECK = 'node apps/docs/scripts/verify-search.mjs http://127.0.0.1:8080'

/** What in a parsed workflow could let the browser check be skipped or ignored. */
function searchCheckProblems(workflow) {
  const job = workflow.jobs?.['docs-site']
  if (!job) return ['jobs.docs-site: missing']
  const problems = triggerProblems(workflow)
  for (const key of ['if', 'continue-on-error', 'needs']) {
    if (job[key] !== undefined) problems.push(`jobs.docs-site: has ${key}`)
  }
  const steps = job.steps ?? []
  for (const step of steps) {
    if (step['continue-on-error'] !== undefined) problems.push(`jobs.docs-site step ${step.name ?? step.uses}: has continue-on-error`)
  }
  // The whole script of the step, so that `|| true` or another address is refused.
  const at = steps.findIndex((s) => s.run?.trim() === SEARCH_CHECK)
  if (at === -1) return [...problems, `jobs.docs-site: does not run ${SEARCH_CHECK}`]
  if (steps[at].if !== undefined) problems.push('jobs.docs-site: the search check has a condition')
  if (steps[at - 1]?.run?.trim() !== SERVED_CHECK) problems.push('jobs.docs-site: the search check does not follow the served site check')
  if (steps[at - 1]?.if !== undefined) problems.push('jobs.docs-site: the served site check has a condition')
  if (!steps[at].env?.CHROME_PATH?.startsWith('/')) problems.push('jobs.docs-site: the search check does not name its browser')
  return problems
}

test('CI tries the search box of the built container and nothing can skip it', async () => {
  assert.deepEqual(searchCheckProblems(await readWorkflow()), [])
})

const searchStep = (w) => w.jobs['docs-site'].steps.find((s) => s.run?.includes('verify-search.mjs'))
const moveSearchStepToEnd = (w) => {
  const steps = w.jobs['docs-site'].steps
  steps.push(...steps.splice(steps.indexOf(searchStep(w)), 1))
}

const SEARCH_MUTATIONS = {
  'no job': [(w) => delete w.jobs['docs-site'], /docs-site: missing/],
  'no step': [(w) => w.jobs['docs-site'].steps.splice(w.jobs['docs-site'].steps.indexOf(searchStep(w)), 1), /does not run node apps\/docs\/scripts\/verify-search/],
  'a condition on the step': [(w) => (searchStep(w).if = "github.event_name == 'push'"), /search check has a condition/],
  'the step run after a failure only': [(w) => (searchStep(w).if = 'always()'), /search check has a condition/],
  'the result ignored': [(w) => (searchStep(w)['continue-on-error'] = true), /has continue-on-error/],
  'the failure swallowed by the shell': [(w) => (searchStep(w).run += ' || true'), /does not run node/],
  'another site': [(w) => (searchStep(w).run = SEARCH_CHECK.replace('127.0.0.1:8080', 'docs.example.test')), /does not run node/],
  'the step after the container is gone': [moveSearchStepToEnd, /does not follow the served site check/],
  'no browser named': [(w) => delete searchStep(w).env, /does not name its browser/],
  'a condition on the job': [(w) => (w.jobs['docs-site'].if = "github.event_name == 'push'"), /docs-site: has if/],
  'continue-on-error on the job': [(w) => (w.jobs['docs-site']['continue-on-error'] = true), /docs-site: has continue-on-error/],
  'a needs': [(w) => (w.jobs['docs-site'].needs = 'test'), /docs-site: has needs/],
  'a paths filter on push': [(w) => (w.on.push.paths = ['apps/docs/**']), /on\.push: has paths$/],
  'no pull_request trigger': [(w) => delete w.on.pull_request, /no pull_request trigger/]
}

test('each search check rule finds the workflow that breaks it', async (t) => {
  for (const [name, [mutate, expected]] of Object.entries(SEARCH_MUTATIONS)) {
    await t.test(name, async () => {
      const workflow = await readWorkflow()
      assert.ok(searchStep(workflow) !== undefined, 'the workflow has no search check to break')
      mutate(workflow)
      const problems = searchCheckProblems(workflow)
      assert.ok(problems.some((p) => expected.test(p)), `${name}: ${JSON.stringify(problems)}`)
    })
  }
})

function matrix(...extra) {
  const run = spawnSync(process.execPath, [RUN_GUIDE, '--matrix', '--json', ...extra], { encoding: 'utf8' })
  assert.equal(run.status, 0, run.stderr)
  return JSON.parse(run.stdout)
}

test('the matrix has two runs for every spec with a client, published first, and one for the rest', async () => {
  const expected = (await loadSpecs()).flatMap(({ name, spec }) => {
    const lang = spec.client?.lang ?? ''
    const published = { guide: name, client: 'published', lang }
    return spec.client ? [published, { guide: name, client: 'local', lang }] : [published]
  })
  assert.deepEqual(matrix(), { include: expected })
  assert.ok(expected.some((e) => e.client === 'local'), 'at least one reference runs against libs/')
})

test('the matrix is sorted by spec name, whatever order the files were written in', async () => {
  const dir = await mkdtemp(path.join(os.tmpdir(), 'gaia-matrix-'))
  try {
    const spec = 'source: x.md\nenv: dir\nafter: []\nteardown: ""\ntimeout_seconds: 60\n'
    await writeFile(path.join(dir, 'b.yaml'), `${spec}client: { lang: go, dir: ~/b }\n`)
    await writeFile(path.join(dir, 'a.yaml'), spec)
    assert.deepEqual(matrix('--specs-dir', dir).include, [
      { guide: 'a', client: 'published', lang: '' },
      { guide: 'b', client: 'published', lang: 'go' },
      { guide: 'b', client: 'local', lang: 'go' }
    ])
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})

test('--matrix without --json is a usage error', () => {
  const run = spawnSync(process.execPath, [RUN_GUIDE, '--matrix'], { encoding: 'utf8' })
  assert.equal(run.status, 2)
  assert.match(run.stderr, /--matrix needs --json/)
})
