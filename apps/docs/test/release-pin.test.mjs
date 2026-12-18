// Release pin (D-08): every version a guide page states equals the tag in
// data/release.yaml, the same tag `make guide-binary` stamps into the binary the
// runner substitutes for the download step. A page that says one version while
// the stamped binary says another fails the page's own `./gaia version` check;
// this test fails earlier and names the page.
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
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
 * download block and the `Gaia <version>` lines of any expected output.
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
