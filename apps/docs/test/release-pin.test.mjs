// Release pin (D-08): every version a guide page states equals the tag in
// data/release.yaml, the same tag `make guide-binary` stamps into the binary the
// runner substitutes for the download step. A page that says one version while
// the stamped binary says another fails the page's own `./gaia version` check;
// this test fails earlier and names the page. The Ansible inventories install the
// same version; `make release-pins` moves all of them together.
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { cp, mkdtemp, readFile, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import { parse as parseYaml } from 'yaml'
import { runnableBlocks } from '../scripts/lib/extract-commands.mjs'
import * as runner from '../scripts/run-guide.mjs'

const APP_DIR = fileURLToPath(new URL('..', import.meta.url))
const REPO_ROOT = path.resolve(APP_DIR, '..', '..')

// The shape of a tag in data/since.yaml: v<major>.<minor>.<patch>[-<pre>[.<n>]].
const TAG_SHAPE = /^v\d+\.\d+\.\d+(-[a-z]+(\.\d+)?)?$/

const readTag = async () => parseYaml(await readFile(path.join(APP_DIR, 'data', 'release.yaml'), 'utf8')).tag

/**
 * Every version a set of blocks states: the `VERSION=` assignments inside a
 * download block, the `gaia_version=` an Ansible command passes, and the
 * `Gaia <version>` lines of any expected output.
 *
 * @returns {{where: string, what: string, value: string}[]}
 */
export function statedVersions(blocks) {
  const out = []
  for (const b of blocks) {
    const where = `${b.file}:${b.line}`
    if (/^# step: download\b/m.test(b.code)) {
      for (const m of b.code.matchAll(/^\s*VERSION=(\S+)/gm)) {
        out.push({ where, what: 'VERSION= assignment', value: m[1].replace(/^["']|["']$/g, '') })
      }
    }
    for (const m of b.code.matchAll(/\bgaia_version=(\S+)/g)) {
      out.push({ where, what: 'gaia_version=', value: m[1] })
    }
    for (const m of (b.expected ?? '').matchAll(/^Gaia (\S+)\s*$/gm)) {
      out.push({ where, what: 'expected Gaia line', value: m[1] })
    }
  }
  return out
}

/** The stated versions that differ from `version` (the tag without its `v`). */
export function versionMismatches(blocks, version) {
  return statedVersions(blocks)
    .filter((s) => s.value !== version)
    .map((s) => `${s.where}: ${s.what} says ${s.value}, release.yaml says ${version}`)
}

test('the helper finds a stale VERSION= in a download block and a stale Gaia line', () => {
  const blocks = [
    { file: 'p.md', line: 5, code: 'cd ~\n# Requires: none\n# step: download gaia=./gaia\nVERSION=0.0.9', expected: undefined },
    { file: 'p.md', line: 20, code: 'cd ~\n# Requires: none\n./gaia version', expected: 'Gaia 0.0.1-rc.17' },
    { file: 'p.md', line: 30, code: 'cd ~\n# Requires: none\nVERSION=7.7.7', expected: undefined }
  ]
  assert.deepEqual(versionMismatches(blocks, '0.0.1-rc.17'), [
    'p.md:5: VERSION= assignment says 0.0.9, release.yaml says 0.0.1-rc.17'
  ])
  assert.equal(versionMismatches(blocks, '0.0.9').length, 1, 'the Gaia line is now the stale one')
  assert.match(versionMismatches(blocks, '0.0.9')[0], /^p\.md:20: expected Gaia line says 0\.0\.1-rc\.17/)
})

test('the helper finds a stale gaia_version= in an Ansible command', () => {
  const blocks = [{ file: 'p.md', line: 5, code: 'cd ~\n# Requires: none\nansible-playbook site.yml \\\n  -e gaia_version=0.0.9 \\\n  -e x=1', expected: undefined }]
  assert.deepEqual(versionMismatches(blocks, '1.2.3'), ['p.md:5: gaia_version= says 0.0.9, release.yaml says 1.2.3'])
  assert.deepEqual(versionMismatches(blocks, '0.0.9'), [])
})

test('the helper accepts blocks that all agree and blocks that state no version', () => {
  const blocks = [
    { file: 'p.md', line: 5, code: 'cd ~\n# Requires: none\n# step: download gaia=./gaia\nVERSION="1.2.3"', expected: undefined },
    { file: 'p.md', line: 9, code: 'cd ~\n# Requires: none\ntrue', expected: undefined }
  ]
  assert.deepEqual(versionMismatches(blocks, '1.2.3'), [])
})

test('release.yaml carries a tag shaped like a since.yaml tag', async () => {
  const tag = await readTag()
  assert.match(tag, TAG_SHAPE)
  assert.equal(TAG_SHAPE.test('0.0.1'), false, 'the leading v is required')
  assert.equal(TAG_SHAPE.test('v1.2'), false)
})

test('every guide spec source states only the release.yaml version', async () => {
  const version = (await readTag()).replace(/^v/, '')
  const specs = await runner.loadSpecs()
  assert.ok(specs.length >= 1, 'at least the quickstart spec exists')
  const problems = []
  for (const { sourcePath } of specs) {
    const file = path.relative(APP_DIR, sourcePath)
    const blocks = runnableBlocks(await readFile(sourcePath, 'utf8'), file)
    problems.push(...versionMismatches(blocks, version))
  }
  assert.deepEqual(problems, [])
})

test('the Ansible inventories install the release.yaml version', async () => {
  const version = (await readTag()).replace(/^v/, '')
  for (const name of ['production', 'staging']) {
    const vars = parseYaml(await readFile(path.join(REPO_ROOT, 'deploy', 'ansible', 'inventories', name, 'group_vars', 'all.yml'), 'utf8'))
    assert.equal(vars.gaia_version, version, `the ${name} inventory: run make release-pins VERSION=${version}`)
  }
})

test('make release-pins moves every pin, and only the pins', async (t) => {
  const root = await mkdtemp(path.join(tmpdir(), 'gaia-pins-'))
  t.after(() => rm(root, { recursive: true, force: true }))
  for (const p of ['apps/docs/data', 'apps/docs/content', 'apps/docs/test/guides', 'deploy/ansible/inventories']) {
    await cp(path.join(REPO_ROOT, p), path.join(root, p), { recursive: true })
  }
  const script = path.join(REPO_ROOT, 'scripts', 'set-release-pins.sh')
  const run = (version) => spawnSync('bash', [script, version], { env: { ...process.env, RELEASE_PINS_ROOT: root }, encoding: 'utf8' })
  const read = (p) => readFile(path.join(root, p), 'utf8')

  for (const bad of ['', 'v9.8.7', '9.8', 'latest', '9.8.7; id']) assert.notEqual(run(bad).status, 0, `accepted ${JSON.stringify(bad)}`)

  const old = (await readTag()).replace(/^v/, '')
  const since = await read('apps/docs/data/since.yaml')
  const result = run('9.8.7-rc.6')
  assert.equal(result.status, 0, result.stderr)
  assert.equal(parseYaml(await read('apps/docs/data/release.yaml')).tag, 'v9.8.7-rc.6')
  for (const name of ['production', 'staging']) {
    assert.equal(parseYaml(await read(`deploy/ansible/inventories/${name}/group_vars/all.yml`)).gaia_version, '9.8.7-rc.6')
  }
  let stated = 0
  for (const { sourcePath } of await runner.loadSpecs()) {
    const rel = path.relative(REPO_ROOT, sourcePath)
    if (!rel.startsWith('apps/docs/')) continue // the skill states no version
    const blocks = runnableBlocks(await read(rel), rel)
    stated += statedVersions(blocks).length
    assert.deepEqual(versionMismatches(blocks, '9.8.7-rc.6'), [])
  }
  assert.ok(stated >= 9, `only ${stated} pins found in the guides`)
  assert.equal(await read('apps/docs/data/since.yaml'), since, 'since.yaml is history, not a pin')
  // and back again: nothing but the version changed
  assert.equal(run(old).status, 0)
  assert.equal(await read('apps/docs/content/deployment/ansible.md'), await readFile(path.join(REPO_ROOT, 'apps/docs/content/deployment/ansible.md'), 'utf8'))
})

test('the guide-binary recipe reads apps/docs/data/release.yaml', async () => {
  const makefile = await readFile(path.join(REPO_ROOT, 'Makefile'), 'utf8')
  const definition = /^GUIDE_RELEASE_FILE\s*:?=\s*(\S+)\s*$/m.exec(makefile)
  assert.ok(definition, 'Makefile defines GUIDE_RELEASE_FILE')
  assert.equal(definition[1], 'apps/docs/data/release.yaml')
  const versionLine = /^guide-binary:\s*export GAIA_BUILD_VERSION\s*:?=.*$/m.exec(makefile)
  assert.ok(versionLine, 'guide-binary exports GAIA_BUILD_VERSION')
  assert.ok(
    versionLine[0].includes('$(GUIDE_RELEASE_FILE)') || versionLine[0].includes('apps/docs/data/release.yaml'),
    'GAIA_BUILD_VERSION is read from the release file'
  )
})
