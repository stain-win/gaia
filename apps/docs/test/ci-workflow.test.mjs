// D-05: every reference integration runs, with both clients, on every push and
// pull request CI handles. These tests read .github/workflows/ci.yml and refuse
// whatever could skip a run or turn a red one green. The rules hold today, so
// each is also tried on a copy of the workflow that breaks it.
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

/** What in a parsed workflow could let a guide run be skipped or ignored. */
function workflowProblems(workflow) {
  const problems = []
  for (const event of ['push', 'pull_request']) {
    if (!(event in (workflow.on ?? {}))) problems.push(`on: no ${event} trigger`)
    for (const filter of ['paths', 'paths-ignore']) {
      if (workflow.on?.[event]?.[filter] !== undefined) problems.push(`on.${event}: has ${filter}`)
    }
  }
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
