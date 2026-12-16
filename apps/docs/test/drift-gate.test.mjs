// The docs drift gate (REF-04, D-16): scripts/check-docs-drift.sh regenerates the
// reference and fails when anything under apps/docs is modified, deleted or new.
// Every outcome is proven against a throwaway git repository: the "regenerate"
// command is a small shell snippet standing in for `make docs-generate`, so the
// proof needs neither Go nor the real tree.
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import test from 'node:test'

const SCRIPT = fileURLToPath(new URL('../../../scripts/check-docs-drift.sh', import.meta.url))
const FIX = 'make docs-generate'

const haveGit = spawnSync('git', ['--version'], { encoding: 'utf8' }).status === 0
const skip = haveGit ? false : 'git is not on PATH; the drift gate cannot be exercised'

const START = 'apps/docs/content/reference/cli/start.md'
const CONFIG = 'apps/docs/content/reference/config.md'
const SITE = 'apps/docs/generated/site.json'

// A throwaway git repo environment: no global or system git config, no signing.
function gitEnv(home) {
  return {
    PATH: process.env.PATH,
    HOME: home,
    GIT_CONFIG_NOSYSTEM: '1',
    GIT_CONFIG_GLOBAL: '/dev/null',
    GIT_AUTHOR_NAME: 'drift test',
    GIT_AUTHOR_EMAIL: 'drift@example.test',
    GIT_COMMITTER_NAME: 'drift test',
    GIT_COMMITTER_EMAIL: 'drift@example.test'
  }
}

function git(cwd, env, ...args) {
  const r = spawnSync('git', ['-c', 'commit.gpgsign=false', ...args], { cwd, env, encoding: 'utf8' })
  assert.equal(r.status, 0, `git ${args.join(' ')} failed: ${r.stderr}`)
  return r.stdout
}

// A repo with the fixture files committed under apps/docs plus one file outside it.
function makeRepo(extra = {}) {
  const root = mkdtempSync(join(tmpdir(), 'gaia-drift-'))
  const home = join(root, 'home')
  const repo = join(root, 'repo')
  mkdirSync(home)
  mkdirSync(repo)
  const env = gitEnv(home)
  git(repo, env, 'init', '-q')
  const files = {
    [START]: '# gaia start\n\nStart the daemon.\n',
    [CONFIG]: '# Configuration\n',
    [SITE]: '{"pages":[]}\n',
    'README.md': 'outside the scoped path\n',
    ...extra
  }
  for (const [rel, body] of Object.entries(files)) {
    const abs = join(repo, rel)
    mkdirSync(join(abs, '..'), { recursive: true })
    writeFileSync(abs, body)
  }
  git(repo, env, 'add', '-A')
  git(repo, env, 'commit', '-q', '-m', 'fixture')
  return { root, repo, env }
}

function runGate({ repo, env }, regenCmd, extraEnv = {}) {
  const r = spawnSync('bash', [SCRIPT], {
    cwd: repo,
    env: { ...env, DOCS_REGEN_CMD: regenCmd, ...extraEnv },
    encoding: 'utf8'
  })
  return { code: r.status, out: r.stdout, err: r.stderr, all: `${r.stdout}${r.stderr}` }
}

function withRepo(fn, extra) {
  const ctx = makeRepo(extra)
  try {
    return fn(ctx)
  } finally {
    rmSync(ctx.root, { recursive: true, force: true })
  }
}

test('clean: a generator that rewrites identical bytes exits 0 and prints nothing', { skip }, () => {
  withRepo((ctx) => {
    const r = runGate(ctx, `printf '# gaia start\\n\\nStart the daemon.\\n' > ${START}; echo noisy generator output; echo more >&2`)
    assert.equal(r.code, 0, r.all)
    assert.equal(r.out, '')
    assert.equal(r.err, '')
  })
})

test('modified: a changed committed file fails, naming the file and the fix command', { skip }, () => {
  withRepo((ctx) => {
    const r = runGate(ctx, `printf '# gaia start\\n\\nStart the daemon now.\\n' > ${START}`)
    assert.equal(r.code, 1, r.all)
    assert.ok(r.all.includes('Generated docs are stale'), r.all)
    assert.ok(r.all.includes(START), r.all)
    assert.ok(r.all.includes(FIX), r.all)
    assert.ok(r.all.includes(`::error file=${START}::stale generated file (modified)`), r.all)
  })
})

test('whitespace-only: one trailing newline still fails', { skip }, () => {
  withRepo((ctx) => {
    const r = runGate(ctx, `printf '\\n' >> ${CONFIG}`)
    assert.equal(r.code, 1, r.all)
    assert.ok(r.all.includes(CONFIG), r.all)
    assert.ok(r.all.includes(FIX), r.all)
  })
})

test('deleted-then-recreated: a file removed in a commit and recreated by the generator fails', { skip }, () => {
  withRepo((ctx) => {
    git(ctx.repo, ctx.env, 'rm', '-q', START)
    git(ctx.repo, ctx.env, 'commit', '-q', '-m', 'delete a generated page')
    const r = runGate(ctx, `mkdir -p apps/docs/content/reference/cli && printf '# gaia start\\n' > ${START}`)
    assert.equal(r.code, 1, r.all)
    assert.ok(r.all.includes(START), r.all)
    assert.ok(r.all.includes('(untracked)'), r.all)
    assert.ok(r.all.includes(FIX), r.all)
  })
})

test('new: an untracked file created under the scoped path fails', { skip }, () => {
  withRepo((ctx) => {
    const added = 'apps/docs/content/reference/cli/brand-new.md'
    const r = runGate(ctx, `printf '# new\\n' > ${added}`)
    assert.equal(r.code, 1, r.all)
    assert.ok(r.all.includes(added), r.all)
    assert.ok(r.all.includes('(untracked)'), r.all)
  })
})

test('new in a new directory: untracked files are listed one by one, not as a directory', { skip }, () => {
  withRepo((ctx) => {
    const added = 'apps/docs/content/reference/newdir/page.md'
    const r = runGate(ctx, `mkdir -p apps/docs/content/reference/newdir && printf '# new\\n' > ${added}`)
    assert.equal(r.code, 1, r.all)
    assert.ok(r.all.includes(added), r.all)
  })
})

test('removed: a generator that deletes a committed generated file fails', { skip }, () => {
  withRepo((ctx) => {
    const r = runGate(ctx, `rm ${SITE}`)
    assert.equal(r.code, 1, r.all)
    assert.ok(r.all.includes(SITE), r.all)
    assert.ok(r.all.includes('(deleted)'), r.all)
    assert.ok(r.all.includes(FIX), r.all)
  })
})

test('outside the scoped path: a change elsewhere is not drift', { skip }, () => {
  withRepo((ctx) => {
    const r = runGate(ctx, `printf 'changed\\n' > README.md`)
    assert.equal(r.code, 0, r.all)
    assert.equal(r.all, '')
  })
})

test('the scope is configurable through DOCS_DRIFT_PATH', { skip }, () => {
  withRepo((ctx) => {
    const r = runGate(ctx, `printf 'changed\\n' > README.md`, { DOCS_DRIFT_PATH: 'README.md' })
    assert.equal(r.code, 1, r.all)
    assert.ok(r.all.includes('README.md'), r.all)
  })
})

test('regenerate failure: a generator that exits 3 fails the gate and says generation failed', { skip }, () => {
  withRepo((ctx) => {
    const r = runGate(ctx, `echo generator exploded >&2; exit 3`)
    assert.notEqual(r.code, 0, r.all)
    assert.notEqual(r.code, 1, 'generation failure must be distinguishable from drift')
    assert.ok(r.err.includes('docs generation failed'), r.all)
    assert.ok(r.err.includes('generator exploded'), 'the generator output is shown on failure')
    assert.ok(!r.all.includes('Generated docs are stale'), r.all)
  })
})

test('a generator that fails after writing is a failure, never a pass', { skip }, () => {
  withRepo((ctx) => {
    const r = runGate(ctx, `printf '# gaia start\\n\\nStart the daemon.\\n' > ${START}; exit 7`)
    assert.notEqual(r.code, 0, r.all)
    assert.ok(r.err.includes('docs generation failed'), r.all)
  })
})

test('a hostile file name cannot forge a workflow command', { skip }, () => {
  withRepo((ctx) => {
    const r = runGate(ctx, `printf 'x\\n' > "apps/docs/evil%name,with:chars.md"`)
    assert.equal(r.code, 1, r.all)
    for (const line of r.all.split('\n')) {
      assert.ok(!/^::(?!error )/.test(line), `unexpected workflow command: ${line}`)
    }
    assert.ok(r.all.includes('evil%25name%2Cwith%3Achars.md'), r.all)
  })
})

test('the gate never commits or stages anything', { skip }, () => {
  withRepo((ctx) => {
    const before = git(ctx.repo, ctx.env, 'rev-parse', 'HEAD')
    const r = runGate(ctx, `printf 'changed\\n' > ${CONFIG}`)
    assert.equal(r.code, 1, r.all)
    assert.equal(git(ctx.repo, ctx.env, 'rev-parse', 'HEAD'), before)
    assert.equal(git(ctx.repo, ctx.env, 'diff', '--cached', '--name-only'), '')
  })
})
