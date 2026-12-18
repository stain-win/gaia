// Guide runner (D-10, D-11, DOCS-02): the page is the test script.
//
//   node scripts/run-guide.mjs <spec> --binary <path> [--linux-binary <path>] [--keep] [--no-substitute]
//   node scripts/run-guide.mjs --list --json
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
// Linux host), for guides that build or run Linux containers. `--no-substitute`
// runs the download blocks too.
//
// Every run's child environment carries a unique COMPOSE_PROJECT_NAME, which
// Compose prefers to a file's top-level `name:`, so a spec's teardown can only
// stop or remove the run's own Compose project.
//
// Specs listed under `after:` run first, in the same sandbox, so a guide can
// build on a finished one. Every `teardown` in the chain always runs, then
// every process group a block started is stopped, then the sandbox is deleted
// unless `--keep` is given. The last output line is exactly `PASS <spec>` or
// `FAIL <spec>: <reason>`; the exit code is 0 only on PASS. Importing this
// module runs nothing; the run starts only when the file is the entry point.
import { spawn, spawnSync } from 'node:child_process'
import { randomBytes } from 'node:crypto'
import { chmod, copyFile, cp, mkdir, mkdtemp, readdir, readFile, rm, stat } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { parse as parseYaml } from 'yaml'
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
const SANDBOX_PREFIX = 'gaia-guide-'
const TAIL_LINES = 40
const TERM_GRACE_MS = 5000
const TEARDOWN_BUDGET_MS = 120_000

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

const expandHome = (p, home) => (p === '~' ? home : p.startsWith('~/') ? path.join(home, p.slice(2)) : p)

/** The directory a block's first line moves into. */
function blockDir(block, home) {
  const target = block.code.split('\n')[0].slice('cd '.length)
  return path.resolve(home, expandHome(target, home))
}

async function exists(p) {
  try {
    await stat(p)
    return true
  } catch {
    return false
  }
}

/** What a block's `# Requires:` line names that is not there yet. */
async function missingPrerequisites(block, cwd, home, env) {
  const req = parseRequires(block.code.split('\n')[1])
  const missing = []
  for (const p of req.paths) {
    if (!(await exists(path.resolve(cwd, expandHome(p, home))))) missing.push(`path ${p}`)
  }
  for (const c of req.commands) {
    const probe = spawnSync('bash', ['-c', 'command -v "$1" >/dev/null 2>&1', 'bash', c], { env })
    if (probe.status !== 0) missing.push(`command ${c}`)
  }
  return missing
}

/**
 * Run `bash` with the given arguments in its own process group. Resolves when
 * the process has exited and its output is drained (or shortly after exit, so
 * a leftover background process that kept a pipe open cannot hang the run).
 * Every group started is recorded so it can be stopped at the end.
 */
function runBash(args, { cwd, env, groups, deadline }) {
  return new Promise((resolve) => {
    const child = spawn('bash', args, { cwd, env, detached: true, stdio: ['ignore', 'pipe', 'pipe'] })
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

/**
 * Run one spec (and the specs it builds on). Returns `{ ok, reason }`; prints
 * a line per block as it goes. Everything it starts is stopped and removed
 * before it returns.
 */
export async function runGuide(
  specName,
  { binary, linuxBinary, platform = process.platform, keep = false, noSubstitute = false, log = console.log, guidesDir = GUIDES_DIR } = {}
) {
  let chain
  try {
    chain = await resolveChain(specName, guidesDir)
  } catch (err) {
    return { ok: false, reason: err.message }
  }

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

  const downloads = noSubstitute
    ? []
    : plan.flatMap(({ block }) => {
        const stepLine = block.code.split('\n')[2]
        return stepLine && /^# step: download /.test(stepLine) ? [parseDownload(stepLine)] : []
      })
  const linux = resolveLinuxBinary({ platform, binary, linuxBinary })
  if (downloads.some((d) => d.gaia)) {
    if (!binary) return { ok: false, reason: '--binary <path> is required: the page has a download step' }
    if (!(await exists(binary))) return { ok: false, reason: `--binary ${binary} does not exist` }
  }
  if (downloads.some((d) => d['gaia-linux'])) {
    if (!linux) return { ok: false, reason: 'page needs a Linux binary; pass --linux-binary' }
    if (!(await exists(linux))) return { ok: false, reason: `--linux-binary ${linux} does not exist` }
  }

  const sandbox = await mkdtemp(path.join(os.tmpdir(), SANDBOX_PREFIX))
  const env = guideEnv(process.env, {
    sandbox,
    spec: specName,
    realHome: os.homedir(),
    suffix: randomBytes(4).toString('hex')
  })
  const groups = new Set()
  const budgetMs = chain[chain.length - 1].spec.timeout_seconds * 1000
  const deadline = Date.now() + budgetMs

  let cleaned = false
  const cleanup = async () => {
    if (cleaned) return
    cleaned = true
    for (const { name, spec } of [...chain].reverse()) {
      if (spec.teardown.trim() === '') continue
      const r = await runBash(['-c', spec.teardown], { cwd: sandbox, env, groups, deadline: Date.now() + TEARDOWN_BUDGET_MS })
      if (r.code !== 0) {
        log(`run-guide: teardown of ${name} exited ${r.code ?? r.signal}; check for leftovers`)
        log(tail(r.output))
      }
    }
    await stopGroups(groups)
    if (keep) log(`run-guide: sandbox kept at ${sandbox}`)
    else if (path.basename(sandbox).startsWith(SANDBOX_PREFIX)) await rm(sandbox, { recursive: true, force: true })
  }
  const onSignal = (sig) => {
    cleanup().finally(() => process.exit(sig === 'SIGINT' ? 130 : 143))
  }
  process.once('SIGINT', onSignal)
  process.once('SIGTERM', onSignal)

  try {
    const total = plan.length
    for (let i = 0; i < total; i++) {
      const { block } = plan[i]
      const where = `${block.file}:${block.line}`
      const label = `run-guide: ${specName} block ${i + 1}/${total} (${where})`
      const cwd = blockDir(block, sandbox)
      if (!(await exists(cwd))) return { ok: false, reason: `${where}: the cd target ${path.relative(sandbox, cwd) || '.'} does not exist in the sandbox yet` }

      const stepLine = block.code.split('\n')[2]
      if (!noSubstitute && stepLine && /^# step: download /.test(stepLine)) {
        const dl = parseDownload(stepLine)
        if (dl.gaia) {
          const dest = path.resolve(cwd, expandHome(dl.gaia, sandbox))
          await mkdir(path.dirname(dest), { recursive: true })
          await copyFile(binary, dest)
          await chmod(dest, 0o755)
          log(`run-guide: download step replaced: ${path.basename(binary)} -> ${path.relative(sandbox, dest)}`)
        }
        if (dl['gaia-linux']) {
          const dest = path.resolve(cwd, expandHome(dl['gaia-linux'], sandbox))
          await mkdir(path.dirname(dest), { recursive: true })
          await copyFile(linux, dest)
          await chmod(dest, 0o755)
          log(`run-guide: download step replaced: ${path.basename(linux)} -> ${path.relative(sandbox, dest)}`)
        }
        if (dl.ansible) {
          const dest = path.resolve(cwd, expandHome(dl.ansible, sandbox))
          await cp(path.join(REPO_ROOT, 'deploy', 'ansible'), dest, { recursive: true })
          log(`run-guide: download step replaced: deploy/ansible -> ${path.relative(sandbox, dest)}`)
        }
        log(`${label} ok`)
        continue
      }

      const missing = await missingPrerequisites(block, cwd, sandbox, env)
      if (missing.length > 0) {
        return { ok: false, reason: `${where}: missing prerequisite ${missing.join(', ')} (named by # Requires:)` }
      }
      const result = await runBash(['-euo', 'pipefail', '-c', block.code], { cwd: sandbox, env, groups, deadline })
      if (result.timedOut) {
        log(tail(result.output))
        return { ok: false, reason: `${where}: the run exceeded its ${budgetMs / 1000} s budget` }
      }
      if (result.code !== 0) {
        log(`${label} exited ${result.code ?? result.signal}; last ${TAIL_LINES} output lines:`)
        log(tail(result.output))
        return { ok: false, reason: `${where}: exit ${result.code ?? result.signal}` }
      }
      if (block.expected !== undefined) {
        const wanted = block.expected.split('\n').map((l) => l.trimEnd()).filter((l) => l.trim() !== '')
        const absent = wanted.find((l) => !result.output.includes(l))
        if (absent !== undefined) {
          log(`${label} output lacks an expected line; last ${TAIL_LINES} output lines:`)
          log(tail(result.output))
          return { ok: false, reason: `${where}: expected output line not found: ${absent}` }
        }
      }
      log(`${label} ok`)
    }
    return { ok: true, reason: '' }
  } finally {
    process.removeListener('SIGINT', onSignal)
    process.removeListener('SIGTERM', onSignal)
    await cleanup()
  }
}

function parseArgs(argv) {
  const opts = { spec: undefined, binary: undefined, linuxBinary: undefined, specsDir: undefined, keep: false, noSubstitute: false, list: false, json: false }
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
    else if (a === '--list') opts.list = true
    else if (a === '--json') opts.json = true
    else if (a.startsWith('-')) throw new Error(`unknown option ${a}`)
    else if (opts.spec === undefined) opts.spec = a
    else throw new Error(`unexpected argument ${a}`)
  }
  return opts
}

const USAGE =
  'usage: run-guide.mjs <spec> --binary <path> [--linux-binary <path>] [--keep] [--no-substitute]\n       run-guide.mjs --list --json\n       (--specs-dir <dir> reads specs from <dir>; tests only)'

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
  if (!opts.spec) {
    console.error(USAGE)
    process.exit(2)
  }
  const binary = opts.binary ? path.resolve(opts.binary) : undefined
  const linuxBinary = opts.linuxBinary ? path.resolve(opts.linuxBinary) : undefined
  const { ok, reason } = await runGuide(opts.spec, {
    binary,
    linuxBinary,
    keep: opts.keep,
    noSubstitute: opts.noSubstitute,
    guidesDir
  })
  console.log(ok ? `PASS ${opts.spec}` : `FAIL ${opts.spec}: ${reason}`)
  process.exit(ok ? 0 : 1)
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main().catch((err) => {
    console.log(`FAIL ${process.argv[2] ?? ''}: ${err.message}`)
    process.exit(1)
  })
}
