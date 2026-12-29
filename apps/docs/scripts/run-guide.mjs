// Guide runner (D-10, D-11, DOCS-02): the page is the test script.
//
//   node scripts/run-guide.mjs <spec> --binary <path> [--linux-binary <path>] [--local-libs] [--keep] [--no-substitute]
//   node scripts/run-guide.mjs --list --json
//   node scripts/run-guide.mjs --matrix --json    one entry per CI run
//
// A spec (data/guides/<spec>.yaml) names a Markdown page. The runner executes
// every fenced `sh` block of that page, in document order, in an empty sandbox
// directory, each in a fresh `bash -euo pipefail` (no shell state is shared
// between blocks), and passes only when the last block's output contains the
// `text` block that follows it. The one block not run verbatim is the one
// marked `# step: download gaia=<path>`: the runner places the `--binary` file
// at that path instead, so the page is exercised against a binary built from
// the current commit (D-11). A `gaia-linux=<path>` marker is replaced the same
// way with the Linux binary (`--linux-binary`, which defaults to `--binary` on a
// Linux host), for guides that build or run Linux containers. An
// `example/<name>=<path>` marker is replaced with this checkout's
// examples/<name> folder (not for `env: systemd`). A `nextjs-leak=<path>` marker,
// which only a page that is not published may use, becomes a folder holding the
// browser leak scanner and the files that make the Next.js app leak on purpose
// (not for `env: systemd`). `--no-substitute` runs the download blocks too.
//
// A spec with `client: { lang, dir }` builds a program with a Gaia client. With
// `--local-libs` the runner swaps that client for this repository's libs/, as
// soon as the project is complete and before the next block; nothing else
// differs from the run without it (D-02). After the last block it reads the
// image's build stage and fails unless the client is the expected one, in both
// kinds of run (lib/client-swap.mjs). With `--local-libs` it also fails unless
// the Compose service named after the client's folder ran an image that was
// built after the swap (D-25).
//
// data/client-waiver.yaml lets an intentional break merge (D-24, D-29). It is
// read on every run of a chain with a `client` key. An entry inverts the verdict
// of the run without `--local-libs`, and switches a prerequisite of its language
// to libs/ (lib/client-waiver.mjs).
//
// Every run's child environment carries a unique COMPOSE_PROJECT_NAME, which
// Compose prefers to a file's top-level `name:`, so a spec's teardown can only
// stop or remove the run's own Compose project.
//
// A spec with `env: systemd` (D-18) runs its blocks inside a privileged Debian 12
// container booted with systemd (scripts/systemd-env/Dockerfile, image
// gaia-guide-systemd:local), as the non-root user `reader` with passwordless sudo,
// one `docker exec` per block. The `gaia` download key is then the Linux binary,
// copied in with `docker cp`; Requires checks run inside the container. The
// container is labelled gaia-guide=1, named per run, and the only thing the
// runner removes. It is never replaced by the developer's own host: the only
// fallback is a Linux host with systemd when `CI=true`.
//
// Specs listed under `after:` run first, in the same sandbox, so a guide can
// build on a finished one. Every `teardown` in the chain always runs, then
// every process group a block started is stopped, then the sandbox is deleted
// unless `--keep` is given; a SIGINT or SIGTERM does the same, once, and exits
// 130 or 143. The last output line is exactly `PASS <spec>` or
// `FAIL <spec>: <reason>`; the exit code is 0 only on PASS. Importing this
// module runs nothing; the run starts only when the file is the entry point.
import { spawn, spawnSync } from 'node:child_process'
import { randomBytes } from 'node:crypto'
import { existsSync } from 'node:fs'
import { chmod, copyFile, cp, mkdir, mkdtemp, readdir, readFile, rm, stat } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { parse as parseYaml } from 'yaml'
import { imageProblem, isComplete, proofProblem, RECIPES, serviceImages } from './lib/client-swap.mjs'
import { judgeRun, prerequisiteSwitches, validateWaivers } from './lib/client-waiver.mjs'
import { exampleFiles } from './lib/example-files.mjs'
import {
  chainProblems,
  parseDownload,
  parseRequires,
  runnableBlocks,
  validateBlock,
  validateSpec
} from './lib/extract-commands.mjs'

const APP_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const REPO_ROOT = path.resolve(APP_DIR, '..', '..')
const GUIDES_DIR = path.join(APP_DIR, 'data', 'guides')
const WAIVER_FILE = path.join(APP_DIR, 'data', 'client-waiver.yaml')
// What the test-only `nextjs-leak` download places (D-16).
const LEAK_SCANNER = path.join(APP_DIR, 'scripts', 'scan-browser-leak.mjs')
const LEAK_FIXTURE = path.join(APP_DIR, 'test', 'fixtures', 'nextjs-leak')
const LEAK_FILES = ['app/leak-client.tsx', 'app/page.tsx']
const SANDBOX_PREFIX = 'gaia-guide-'
const TAIL_LINES = 40
const TERM_GRACE_MS = 5000
const TEARDOWN_BUDGET_MS = 120_000

// The systemd guide environment (D-18).
const SYSTEMD_IMAGE = 'gaia-guide-systemd:local'
const SYSTEMD_DIR = path.join(APP_DIR, 'scripts', 'systemd-env')
const SYSTEMD_USER = 'reader'
const SYSTEMD_HOME = `/home/${SYSTEMD_USER}`
const SYSTEMD_BUILD_BUDGET_MS = 600_000
const SYSTEMD_BOOT_BUDGET_MS = 60_000
export const GUIDE_LABEL = 'gaia-guide=1'

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

/**
 * The Linux binary a `gaia-linux` download marker is replaced with: the explicit
 * `--linux-binary`, else `--binary` when the host is Linux, else nothing.
 */
export function resolveLinuxBinary({ platform, binary, linuxBinary }) {
  if (linuxBinary) return linuxBinary
  return platform === 'linux' ? binary : undefined
}

/**
 * The environment of every block and teardown of one run: the parent's, with
 * `HOME` the sandbox, `DOCKER_CONFIG` kept on the real home's Docker settings
 * unless already set, and a `COMPOSE_PROJECT_NAME` unique to the run.
 */
export function guideEnv(parentEnv, { sandbox, spec, realHome, suffix }) {
  const env = { ...parentEnv, HOME: sandbox, COMPOSE_PROJECT_NAME: `gaia-guide-${spec}-${suffix}` }
  if (!parentEnv.DOCKER_CONFIG) env.DOCKER_CONFIG = path.join(realHome, '.docker')
  return env
}

/** Spec names in the guides directory, sorted. */
export async function listSpecs(guidesDir = GUIDES_DIR) {
  let entries
  try {
    entries = await readdir(guidesDir)
  } catch (err) {
    if (err.code === 'ENOENT') return []
    throw err
  }
  return entries
    .filter((f) => f.endsWith('.yaml'))
    .map((f) => f.slice(0, -'.yaml'.length))
    .sort()
}

/** One validated spec by name; throws naming the spec when it is missing or invalid. */
async function loadSpec(name, guidesDir) {
  let text
  try {
    text = await readFile(path.join(guidesDir, `${name}.yaml`), 'utf8')
  } catch (err) {
    if (err.code === 'ENOENT') throw new Error(`no spec named ${JSON.stringify(name)} in data/guides`)
    throw err
  }
  return validateSpec(parseYaml(text), name)
}

/**
 * Every spec of a directory, validated: `{ name, spec, sourcePath }` sorted by
 * name, where `sourcePath` is the absolute path of the page the spec runs. A
 * spec `source` is relative to apps/docs, or absolute (tests only).
 */
export async function loadSpecs(guidesDir = GUIDES_DIR) {
  const specs = []
  for (const name of await listSpecs(guidesDir)) {
    const spec = await loadSpec(name, guidesDir)
    specs.push({ name, spec, sourcePath: path.resolve(APP_DIR, spec.source) })
  }
  return specs
}

/**
 * The CI matrix, sorted by spec name: one run per spec as committed, and for a
 * spec with a `client` a second one against this repository's libs/, after it.
 */
export async function guideMatrix(guidesDir = GUIDES_DIR) {
  const include = (await loadSpecs(guidesDir)).flatMap(({ name, spec }) =>
    (spec.client ? ['published', 'local'] : ['published']).map((client) => ({
      guide: name,
      client,
      lang: spec.client?.lang ?? ''
    }))
  )
  return { include }
}

/** The specs to run, `after` specs first, the requested spec last. Cycles throw. */
async function resolveChain(name, guidesDir) {
  const chain = []
  const done = new Set()
  const stack = []
  const visit = async (n) => {
    if (stack.includes(n)) throw new Error(`spec cycle: ${[...stack, n].join(' -> ')}`)
    if (done.has(n)) return
    stack.push(n)
    const spec = await loadSpec(n, guidesDir)
    for (const dep of spec.after) await visit(dep)
    stack.pop()
    done.add(n)
    chain.push({ name: n, spec })
  }
  await visit(name)
  return chain
}

const expandHome = (p, home, P = path) => (p === '~' ? home : p.startsWith('~/') ? P.join(home, p.slice(2)) : p)

/** The directory a block's first line moves into; `P` is the path module of the machine the block runs on. */
function blockDir(block, home, P = path) {
  const target = block.code.split('\n')[0].slice('cd '.length)
  return P.resolve(home, expandHome(target, home, P))
}

/** The name of a run's systemd container: `gaia-guide-<spec>-<suffix>`. */
export function systemdContainerName(spec, suffix) {
  return `gaia-guide-${spec}-${suffix}`
}

/** `docker run` arguments that boot the systemd image: privileged, host cgroup namespace, nothing published. */
export function systemdRunArgs(name) {
  return [
    'run', '-d', '--name', name, '--label', GUIDE_LABEL,
    '--privileged', '--cgroupns=host',
    '-v', '/sys/fs/cgroup:/sys/fs/cgroup:rw',
    '--tmpfs', '/run', '--tmpfs', '/run/lock',
    SYSTEMD_IMAGE
  ]
}

/** `docker exec` arguments that run one block in the container, as the guide user in its home. */
export function systemdExecArgs(name, code, { user = SYSTEMD_USER, cwd = SYSTEMD_HOME } = {}) {
  return ['exec', '-u', user, '-w', cwd, name, 'bash', '-euo', 'pipefail', '-c', code]
}

/**
 * Whether the blocks of a `systemd` spec may run on the machine that runs the
 * guide when the container cannot boot: only in CI, on Linux, with systemd as
 * init. A developer's machine never qualifies, so a privileged guide command
 * (useradd, systemctl) cannot run on it.
 */
export function systemdHostFallbackAllowed({ ci, platform, hostHasSystemd }) {
  return ci === 'true' && platform === 'linux' && hostHasSystemd === true
}

async function exists(p) {
  try {
    await stat(p)
    return true
  } catch {
    return false
  }
}

/**
 * What a block's `# Requires:` line names that is not there yet. With a `box`
 * (the systemd container) every check runs inside it: paths as root, because a
 * path under a service user's 0750 directory is invisible to the guide user, and
 * commands as the guide user, whose `PATH` is the reader's.
 */
async function missingPrerequisites(block, cwd, home, env, box) {
  const P = box ? path.posix : path
  const req = parseRequires(block.code.split('\n')[1])
  const missing = []
  for (const p of req.paths) {
    const full = P.resolve(cwd, expandHome(p, home, P))
    const present = box ? (await box.asRoot(['test', '-e', full])).code === 0 : await exists(full)
    if (!present) missing.push(`path ${p}`)
  }
  for (const c of req.commands) {
    const probe = box
      ? await box.docker(['exec', '-u', SYSTEMD_USER, box.name, 'bash', '-c', 'command -v "$1" >/dev/null 2>&1', 'bash', c])
      : spawnSync('bash', ['-c', 'command -v "$1" >/dev/null 2>&1', 'bash', c], { env })
    if ((probe.code ?? probe.status) !== 0) missing.push(`command ${c}`)
  }
  return missing
}

/**
 * Run a command (`bash`, or `docker` for the systemd environment) in its own process group. Resolves when
 * the process has exited and its output is drained (or shortly after exit, so
 * a leftover background process that kept a pipe open cannot hang the run).
 * Every group started is recorded so it can be stopped at the end.
 */
function runProcess(command, args, { cwd, env, groups, deadline }) {
  return new Promise((resolve) => {
    const child = spawn(command, args, { cwd, env, detached: true, stdio: ['ignore', 'pipe', 'pipe'] })
    if (child.pid) groups.add(child.pid)
    const chunks = []
    let timedOut = false
    let settled = false
    const finish = (code, signal) => {
      if (settled) return
      settled = true
      clearTimeout(killTimer)
      resolve({ code, signal, timedOut, output: chunks.join('') })
    }
    const killTimer = setTimeout(
      () => {
        timedOut = true
        try {
          process.kill(-child.pid, 'SIGKILL')
        } catch {
          /* already gone */
        }
      },
      Math.max(1, deadline - Date.now())
    )
    child.stdout.on('data', (d) => chunks.push(d.toString()))
    child.stderr.on('data', (d) => chunks.push(d.toString()))
    child.on('error', (err) => {
      chunks.push(`${err.message}\n`)
      finish(127, null)
    })
    child.on('exit', (code, signal) => {
      setTimeout(() => finish(code, signal), 1500).unref()
    })
    child.on('close', (code, signal) => finish(code, signal))
  })
}

const runBash = (args, opts) => runProcess('bash', args, opts)

function groupAlive(pgid) {
  try {
    process.kill(-pgid, 0)
    return true
  } catch {
    return false
  }
}

/** SIGTERM every recorded group, SIGKILL whatever is left after the grace. */
async function stopGroups(groups) {
  const live = [...groups].filter(groupAlive)
  for (const pgid of live) {
    try {
      process.kill(-pgid, 'SIGTERM')
    } catch {
      /* gone between the check and the signal */
    }
  }
  const end = Date.now() + TERM_GRACE_MS
  while (Date.now() < end && live.some(groupAlive)) await sleep(100)
  for (const pgid of live.filter(groupAlive)) {
    try {
      process.kill(-pgid, 'SIGKILL')
    } catch {
      /* gone */
    }
  }
}

const tail = (output) =>
  output
    .split('\n')
    .filter((l, i, all) => !(i === all.length - 1 && l === ''))
    .slice(-TAIL_LINES)
    .map((l) => `    ${l}`)
    .join('\n')

/** The last non-empty line of some output, for a one-line reason. */
const lastLine = (output) => output.split('\n').map((l) => l.trim()).filter((l) => l !== '').pop() ?? ''

/**
 * Build the systemd image, start the container and wait until systemd reports
 * `running` (or `degraded`, which a container with a few masked units reaches).
 * `run` is `docker <args>` with a budget in milliseconds.
 */
async function bootSystemd(name, run) {
  const build = await run(['build', '-q', '-t', SYSTEMD_IMAGE, '-f', path.join(SYSTEMD_DIR, 'Dockerfile'), SYSTEMD_DIR], SYSTEMD_BUILD_BUDGET_MS)
  if (build.code !== 0) return { ok: false, reason: `building ${SYSTEMD_IMAGE} failed: ${lastLine(build.output)}` }
  const started = await run(systemdRunArgs(name), 120_000)
  if (started.code !== 0) return { ok: false, reason: `starting the container failed: ${lastLine(started.output)}` }
  const end = Date.now() + SYSTEMD_BOOT_BUDGET_MS
  let last = ''
  while (Date.now() < end) {
    const r = await run(['exec', name, 'systemctl', 'is-system-running', '--wait'], Math.max(1000, end - Date.now()))
    last = lastLine(r.output)
    if (last === 'running' || last === 'degraded') return { ok: true, state: last }
    if (/is not running/.test(r.output)) break
    await sleep(1000)
  }
  return { ok: false, reason: `systemd did not reach running within ${SYSTEMD_BOOT_BUDGET_MS / 1000} s (last state: ${last || 'none'})` }
}

/**
 * Copy a file (or the contents of a directory) into the container. A target under
 * the guide user's home is handed to that user; any other target stays root's,
 * mode 0755 (directories: world-readable and searchable).
 */
async function placeInBox(box, src, dest, { directory = false } = {}) {
  const underHome = dest === SYSTEMD_HOME || dest.startsWith(`${SYSTEMD_HOME}/`)
  const steps = [
    () => box.docker(['exec', '-u', underHome ? SYSTEMD_USER : 'root', box.name, 'mkdir', '-p', directory ? dest : path.posix.dirname(dest)]),
    () => box.docker(['cp', directory ? `${src}/.` : src, `${box.name}:${dest}`]),
    ...(underHome ? [() => box.asRoot(['chown', '-R', `${SYSTEMD_USER}:${SYSTEMD_USER}`, dest])] : []),
    () => box.asRoot(directory ? ['chmod', '-R', 'a+rX', dest] : ['chmod', '0755', dest])
  ]
  for (const step of steps) {
    const r = await step()
    if (r.code !== 0) throw new Error(`placing ${dest} in the container failed: ${lastLine(r.output)}`)
  }
}

/** The waiver file, validated against the pins of the given recipes. */
async function loadWaivers(waiverFile, clients) {
  const pins = {}
  for (const [lang, recipe] of Object.entries(clients)) pins[lang] = await recipe.pin(REPO_ROOT)
  return validateWaivers(parseYaml(await readFile(waiverFile, 'utf8')), pins)
}

/**
 * Run one spec (and the specs it builds on) and judge it. Returns
 * `{ ok, reason }`; prints a line per block as it goes. A failed block adds
 * `spec`, the spec it belongs to, and `output`, its combined output. Everything
 * it starts is stopped and removed before it returns.
 */
export async function runGuide(specName, options = {}) {
  const {
    localLibs = false,
    clients = RECIPES,
    log = console.log,
    guidesDir = GUIDES_DIR,
    waiverFile = WAIVER_FILE
  } = options
  let chain
  try {
    chain = await resolveChain(specName, guidesDir)
  } catch (err) {
    return { ok: false, reason: err.message }
  }
  if (localLibs && !chain[chain.length - 1].spec.client) {
    return { ok: false, usage: true, reason: `--local-libs: spec ${specName} has no client key, so there is no client to swap` }
  }

  let waivers = []
  if (chain.some(({ spec }) => spec.client)) {
    try {
      waivers = await loadWaivers(waiverFile, clients)
    } catch (err) {
      return { ok: false, reason: `${path.relative(APP_DIR, waiverFile)}: ${err.message}` }
    }
  }
  const switched = prerequisiteSwitches(chain, waivers)
  for (const { lang, version, reason } of waivers) {
    log(`run-guide: a client waiver is active for ${lang} ${version}: ${reason}`)
  }
  for (const { name, spec } of chain.filter((link) => switched.includes(link.name))) {
    log(`run-guide: ${spec.client.dir} of ${name}, a prerequisite, is switched to libs/ while its language has a waiver (D-29)`)
  }

  const result = await runChain(specName, chain, { ...options, localLibs, clients, log, switched })
  const verdict = judgeRun(chain, waivers, { localLibs, result })
  if (verdict.note) log(`run-guide: ${verdict.note}`)
  const { note, ...rest } = verdict
  return rest
}

/** The run itself: every block of the chain, then the proof, then the clean-up. */
async function runChain(
  specName,
  chain,
  { binary, linuxBinary, platform = process.platform, keep = false, noSubstitute = false, localLibs, clients, images = serviceImages, log, switched }
) {

  // Read and check every page before anything runs.
  const plan = []
  const problems = []
  for (const { name, spec } of chain) {
    const source = path.resolve(APP_DIR, spec.source)
    const file = path.relative(APP_DIR, source)
    let markdown
    try {
      markdown = await readFile(source, 'utf8')
    } catch (err) {
      return { ok: false, reason: `${file}: cannot read the spec source (${err.code ?? err.message})` }
    }
    let blocks
    try {
      blocks = runnableBlocks(markdown, file)
    } catch (err) {
      return { ok: false, reason: err.message }
    }
    if (blocks.length === 0) return { ok: false, reason: chainProblems(blocks, file).join('; ') }
    for (const block of blocks) problems.push(...validateBlock(block))
    problems.push(...chainProblems(blocks, file))
    for (const block of blocks) plan.push({ spec: name, block })
  }
  if (problems.length > 0) return { ok: false, reason: problems.join('; ') }

  const envKinds = [...new Set(chain.map(({ spec }) => spec.env))]
  if (envKinds.length > 1) {
    return { ok: false, reason: `the specs of one run must share an env, found ${envKinds.join(', ')}` }
  }
  const systemdEnv = envKinds[0] === 'systemd'

  const downloads = noSubstitute
    ? []
    : plan.flatMap(({ block }) => {
        const stepLine = block.code.split('\n')[2]
        return stepLine && /^# step: download /.test(stepLine) ? [parseDownload(stepLine)] : []
      })
  const linux = resolveLinuxBinary({ platform, binary, linuxBinary })
  // In the systemd environment the `gaia` key is the Linux binary the container runs.
  if (downloads.some((d) => d.gaia && !systemdEnv)) {
    if (!binary) return { ok: false, reason: '--binary <path> is required: the page has a download step' }
    if (!(await exists(binary))) return { ok: false, reason: `--binary ${binary} does not exist` }
  }
  if (downloads.some((d) => d['gaia-linux'] || (systemdEnv && d.gaia))) {
    if (!linux) return { ok: false, reason: 'page needs a Linux binary; pass --linux-binary' }
    if (!(await exists(linux))) return { ok: false, reason: `--linux-binary ${linux} does not exist` }
  }
  if (systemdEnv && downloads.some((d) => d['nextjs-leak'])) {
    return { ok: false, reason: 'the nextjs-leak download key works only in a dir spec, not env: systemd' }
  }
  // List every example a page asks for now, so a wrong name fails before anything runs.
  const examples = new Map()
  for (const key of downloads.flatMap((d) => Object.keys(d))) {
    if (!key.startsWith('example/')) continue
    if (systemdEnv) return { ok: false, reason: `the ${key} download key works only in a dir spec, not env: systemd` }
    try {
      examples.set(key, exampleFiles(key.slice('example/'.length), REPO_ROOT))
    } catch (err) {
      return { ok: false, reason: err.message }
    }
  }

  const sandbox = await mkdtemp(path.join(os.tmpdir(), SANDBOX_PREFIX))
  const suffix = randomBytes(4).toString('hex')
  const env = guideEnv(process.env, { sandbox, spec: specName, realHome: os.homedir(), suffix })
  const groups = new Set()
  const budgetMs = chain[chain.length - 1].spec.timeout_seconds * 1000
  const deadline = Date.now() + budgetMs

  // The client projects of the chain. `due` ones are swapped to libs/: the
  // tested one under --local-libs, a prerequisite while a waiver is active.
  const projects = chain
    .filter(({ spec }) => spec.client)
    .map(({ name, spec }) => ({
      name,
      shown: spec.client.dir,
      dir: expandHome(spec.client.dir, sandbox),
      recipe: clients[spec.client.lang],
      due: (localLibs && name === specName) || switched.includes(name),
      swapped: false,
      // What Compose had built and run for the service at the swap (D-25).
      atSwap: null
    }))
  // What the recipes run their tools with: the runner's deadline and clean-up.
  const run = (command, args, { cwd, env: toolEnv }) => runProcess(command, args, { cwd, env: toolEnv, groups, deadline })
  // The Compose service of a client project is named after its folder.
  const readImages = (project) => images(env.COMPOSE_PROJECT_NAME, path.basename(project.dir), { run })
  const needs = (p) => `client project ${p.shown} never became complete (needs ${p.recipe.files.join(', ')})`

  // The systemd container of this run, or null (a `dir` spec, or the CI host fallback).
  let box = null
  const makeBox = (name) => {
    const docker = (args, ms = 60_000) => runProcess('docker', args, { cwd: sandbox, env, groups, deadline: Date.now() + ms })
    return { name, docker, asRoot: (cmd, ms) => docker(['exec', '-u', 'root', name, ...cmd], ms) }
  }

  const removeRun = async () => {
    for (const { name, spec } of [...chain].reverse()) {
      if (spec.teardown.trim() === '') continue
      const r = box
        ? await runProcess('docker', systemdExecArgs(box.name, spec.teardown), { cwd: sandbox, env, groups, deadline: Date.now() + TEARDOWN_BUDGET_MS })
        : await runBash(['-c', spec.teardown], { cwd: sandbox, env, groups, deadline: Date.now() + TEARDOWN_BUDGET_MS })
      if (r.code !== 0) {
        log(`run-guide: teardown of ${name} exited ${r.code ?? r.signal}; check for leftovers`)
        log(tail(r.output))
      }
    }
    if (box) {
      // Only this run's own container, by its unique name.
      const r = await box.docker(['rm', '-f', box.name], TEARDOWN_BUDGET_MS)
      if (r.code !== 0) log(`run-guide: could not remove container ${box.name}: ${lastLine(r.output)}`)
    }
    await stopGroups(groups)
    if (keep) log(`run-guide: sandbox kept at ${sandbox}`)
    else if (path.basename(sandbox).startsWith(SANDBOX_PREFIX)) await rm(sandbox, { recursive: true, force: true })
  }
  // One clean-up, and every caller waits for that same one: a caller that got
  // an early return could end the process before the sandbox is removed (D-23).
  let cleaning
  const cleanup = () => (cleaning ??= removeRun())
  // The exit code of the first signal. The handler stays registered until the
  // clean-up is done, so a later signal cannot fall back to ending the process.
  let stopped = null
  const onSignal = (sig) => {
    if (stopped !== null) return
    stopped = sig === 'SIGINT' ? 130 : 143
    cleanup().finally(() => process.exit(stopped))
  }
  process.on('SIGINT', onSignal)
  process.on('SIGTERM', onSignal)
  // The clean-up stops the block that is running; nothing may be started after it.
  const interrupted = { ok: false, reason: 'interrupted by a signal' }

  try {
    if (systemdEnv) {
      const name = systemdContainerName(specName, suffix)
      box = makeBox(name)
      const boot = await bootSystemd(name, box.docker)
      if (boot.ok) {
        log(`run-guide: systemd container ${name} is ${boot.state}`)
      } else {
        await box.docker(['rm', '-f', name], TEARDOWN_BUDGET_MS)
        box = null
        if (!systemdHostFallbackAllowed({ ci: process.env.CI, platform, hostHasSystemd: existsSync('/run/systemd/system') })) {
          return {
            ok: false,
            reason: `the systemd environment is unavailable (${boot.reason}); the host fallback runs only when CI=true on a Linux host with systemd`
          }
        }
        log('run-guide: systemd container unavailable, using CI host')
        log(`run-guide: ${boot.reason}`)
      }
    }

    const total = plan.length
    for (let i = 0; i < total; i++) {
      // Before anything that starts a tool or writes into the sandbox.
      if (stopped !== null) return interrupted
      const { block } = plan[i]
      for (const project of projects) {
        if (!project.due || project.swapped || !(await isComplete(project.dir, project.recipe))) continue
        // Read before the swap: the last block may have built and started the project.
        if (localLibs && project.name === specName) {
          try {
            project.atSwap = await readImages(project)
            const known = new Set([...project.atSwap.built, ...project.atSwap.ran.map(({ image }) => image)])
            log(`run-guide: images of ${project.shown} before the swap: ${[...known].map((id) => id.slice(0, 19)).join(', ') || 'none'}`)
          } catch (err) {
            // The run goes on, so its blocks are still tested, and fails at the end.
            log(`run-guide: cannot read the images of ${project.shown} before the swap: ${err.message}`)
          }
        }
        try {
          const what = await project.recipe.swap(project.dir, REPO_ROOT, { run })
          log(`run-guide: client swapped in ${project.shown}: ${what}`)
        } catch (err) {
          return { ok: false, reason: `swapping the client in ${project.shown} failed: ${err.message}` }
        }
        project.swapped = true
      }
      if (stopped !== null) return interrupted
      const where = `${block.file}:${block.line}`
      const label = `run-guide: ${specName} block ${i + 1}/${total} (${where})`
      const home = box ? SYSTEMD_HOME : sandbox
      const P = box ? path.posix : path
      const cwd = blockDir(block, home, P)
      const cwdThere = box ? (await box.asRoot(['test', '-d', cwd])).code === 0 : await exists(cwd)
      if (!cwdThere) {
        const shown = box ? cwd : path.relative(sandbox, cwd) || '.'
        return { ok: false, reason: `${where}: the cd target ${shown} does not exist in the ${box ? 'container' : 'sandbox'} yet` }
      }

      const stepLine = block.code.split('\n')[2]
      if (!noSubstitute && stepLine && /^# step: download /.test(stepLine)) {
        const dl = parseDownload(stepLine)
        const items = []
        if (dl.gaia) items.push({ rel: dl.gaia, src: systemdEnv ? linux : binary })
        if (dl['gaia-linux']) items.push({ rel: dl['gaia-linux'], src: linux })
        if (dl.ansible) {
          items.push({ rel: dl.ansible, src: path.join(REPO_ROOT, 'deploy', 'ansible'), directory: true, label: 'deploy/ansible' })
        }
        if (dl['nextjs-leak']) {
          const rel = dl['nextjs-leak']
          items.push({ rel, src: LEAK_FIXTURE, files: LEAK_FILES, label: path.relative(REPO_ROOT, LEAK_FIXTURE) })
          items.push({ rel: path.posix.join(rel, path.basename(LEAK_SCANNER)), src: LEAK_SCANNER })
        }
        for (const [key, rel] of Object.entries(dl)) {
          if (!key.startsWith('example/')) continue
          const label = `examples/${key.slice('example/'.length)}`
          items.push({ rel, src: path.join(REPO_ROOT, label), files: examples.get(key), label })
        }
        for (const { rel, src, directory = false, files, label: what = path.basename(src) } of items) {
          const dest = P.resolve(cwd, expandHome(rel, home, P))
          // An example is exactly the listed files, never what else lies in the folder.
          if (files) {
            if (await exists(dest)) {
              return { ok: false, reason: `${where}: ${what} cannot be placed, ${path.relative(sandbox, dest)} already exists` }
            }
            for (const file of files) {
              const from = path.join(src, file)
              const to = path.join(dest, file)
              await mkdir(path.dirname(to), { recursive: true })
              await copyFile(from, to)
              await chmod(to, (await stat(from)).mode & 0o777)
            }
            log(`run-guide: download step replaced: ${what} -> ${path.relative(sandbox, dest)}`)
          } else if (box) {
            try {
              await placeInBox(box, src, dest, { directory })
            } catch (err) {
              return { ok: false, reason: `${where}: ${err.message}` }
            }
            log(`run-guide: download step replaced: ${what} -> container:${dest}`)
          } else {
            if (directory) {
              await cp(src, dest, { recursive: true })
            } else {
              await mkdir(path.dirname(dest), { recursive: true })
              await copyFile(src, dest)
              await chmod(dest, 0o755)
            }
            log(`run-guide: download step replaced: ${what} -> ${path.relative(sandbox, dest)}`)
          }
        }
        log(`${label} ok`)
        continue
      }

      const missing = await missingPrerequisites(block, cwd, home, env, box)
      if (missing.length > 0) {
        return { ok: false, reason: `${where}: missing prerequisite ${missing.join(', ')} (named by # Requires:)` }
      }
      if (stopped !== null) return interrupted
      const result = box
        ? await runProcess('docker', systemdExecArgs(box.name, block.code), { cwd: sandbox, env, groups, deadline })
        : await runBash(['-euo', 'pipefail', '-c', block.code], { cwd: sandbox, env, groups, deadline })
      if (result.timedOut) {
        log(tail(result.output))
        return { ok: false, reason: `${where}: the run exceeded its ${budgetMs / 1000} s budget`, spec: plan[i].spec, output: result.output }
      }
      if (result.code !== 0) {
        log(`${label} exited ${result.code ?? result.signal}; last ${TAIL_LINES} output lines:`)
        log(tail(result.output))
        // `exited` marks the one kind of failure a client waiver may invert: the
        // block ran to its end and returned an error. A kill by signal is not it,
        // and neither is a timeout or a wrong output.
        const exited = result.code !== null
        return { ok: false, reason: `${where}: exit ${result.code ?? result.signal}`, spec: plan[i].spec, output: result.output, exited }
      }
      if (block.expected !== undefined) {
        const wanted = block.expected.split('\n').map((l) => l.trimEnd()).filter((l) => l.trim() !== '')
        const absent = wanted.find((l) => !result.output.includes(l))
        if (absent !== undefined) {
          log(`${label} output lacks an expected line; last ${TAIL_LINES} output lines:`)
          log(tail(result.output))
          return { ok: false, reason: `${where}: expected output line not found: ${absent}`, spec: plan[i].spec, output: result.output }
        }
      }
      log(`${label} ok`)
    }

    for (const project of projects) {
      if (project.name !== specName && !project.due) continue
      if (!(await isComplete(project.dir, project.recipe))) return { ok: false, reason: needs(project) }
      if (project.due && !project.swapped) {
        return { ok: false, reason: `the client project ${project.shown} was not swapped: it was complete only after the last block, so nothing was built with libs/` }
      }
    }
    if (stopped !== null) return interrupted
    // Which client was built, for the spec under test, in both kinds of run.
    const tested = projects.find((p) => p.name === specName)
    if (tested) {
      try {
        const proof = await tested.recipe.proof(tested.dir, `gaia-guide-proof-${specName}-${suffix}`, { run })
        log(`run-guide: client proof for ${specName} (${proof.source}): ${proof.evidence}`)
        let problem = proofProblem(proof, { local: localLibs, pin: await tested.recipe.pin(REPO_ROOT) })
        // The proof built the folder again; this is about the image the page ran.
        if (!problem && localLibs) {
          const service = path.basename(tested.dir)
          const atEnd = await readImages(tested)
          problem = imageProblem({ project: env.COMPOSE_PROJECT_NAME, service, atSwap: tested.atSwap, atEnd })
          if (!problem) log(`run-guide: the service ${service} ran ${atEnd.ran[0].image.slice(0, 19)}, built after the swap`)
        }
        if (problem) return { ok: false, reason: `client proof failed for ${tested.shown}: ${problem}` }
      } catch (err) {
        return { ok: false, reason: `client proof failed for ${tested.shown}: ${err.message}` }
      }
    }
    return { ok: true, reason: '' }
  } finally {
    try {
      await cleanup()
    } finally {
      process.removeListener('SIGINT', onSignal)
      process.removeListener('SIGTERM', onSignal)
      if (stopped !== null) process.exit(stopped)
    }
  }
}

function parseArgs(argv) {
  const opts = { spec: undefined, binary: undefined, linuxBinary: undefined, specsDir: undefined, keep: false, noSubstitute: false, localLibs: false, waivers: undefined, list: false, matrix: false, json: false }
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i]
    if (a === '--binary') opts.binary = argv[++i]
    else if (a.startsWith('--binary=')) opts.binary = a.slice('--binary='.length)
    else if (a === '--linux-binary') opts.linuxBinary = argv[++i]
    else if (a.startsWith('--linux-binary=')) opts.linuxBinary = a.slice('--linux-binary='.length)
    else if (a === '--specs-dir') opts.specsDir = argv[++i]
    else if (a.startsWith('--specs-dir=')) opts.specsDir = a.slice('--specs-dir='.length)
    else if (a === '--keep') opts.keep = true
    else if (a === '--no-substitute') opts.noSubstitute = true
    else if (a === '--local-libs') opts.localLibs = true
    else if (a === '--waivers') opts.waivers = argv[++i]
    else if (a.startsWith('--waivers=')) opts.waivers = a.slice('--waivers='.length)
    else if (a === '--list') opts.list = true
    else if (a === '--matrix') opts.matrix = true
    else if (a === '--json') opts.json = true
    else if (a.startsWith('-')) throw new Error(`unknown option ${a}`)
    else if (opts.spec === undefined) opts.spec = a
    else throw new Error(`unexpected argument ${a}`)
  }
  return opts
}

const USAGE =
  'usage: run-guide.mjs <spec> --binary <path> [--linux-binary <path>] [--local-libs] [--keep] [--no-substitute]\n       run-guide.mjs --list --json\n       run-guide.mjs --matrix --json\n       (--specs-dir <dir> reads specs from <dir>, --waivers <file> the waiver file; tests only)'

async function main() {
  let opts
  try {
    opts = parseArgs(process.argv.slice(2))
  } catch (err) {
    console.error(`${err.message}\n${USAGE}`)
    process.exit(2)
  }
  const guidesDir = opts.specsDir ? path.resolve(opts.specsDir) : GUIDES_DIR
  if (opts.list) {
    if (!opts.json) {
      console.error(`--list needs --json\n${USAGE}`)
      process.exit(2)
    }
    console.log(JSON.stringify(await listSpecs(guidesDir)))
    return
  }
  if (opts.matrix) {
    if (!opts.json) {
      console.error(`--matrix needs --json\n${USAGE}`)
      process.exit(2)
    }
    console.log(JSON.stringify(await guideMatrix(guidesDir)))
    return
  }
  if (!opts.spec) {
    console.error(USAGE)
    process.exit(2)
  }
  const binary = opts.binary ? path.resolve(opts.binary) : undefined
  const linuxBinary = opts.linuxBinary ? path.resolve(opts.linuxBinary) : undefined
  const { ok, reason, usage } = await runGuide(opts.spec, {
    binary,
    linuxBinary,
    keep: opts.keep,
    noSubstitute: opts.noSubstitute,
    localLibs: opts.localLibs,
    waiverFile: opts.waivers ? path.resolve(opts.waivers) : undefined,
    guidesDir
  })
  if (usage) {
    console.error(`${reason}\n${USAGE}`)
    process.exit(2)
  }
  console.log(ok ? `PASS ${opts.spec}` : `FAIL ${opts.spec}: ${reason}`)
  process.exit(ok ? 0 : 1)
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main().catch((err) => {
    console.log(`FAIL ${process.argv[2] ?? ''}: ${err.message}`)
    process.exit(1)
  })
}
