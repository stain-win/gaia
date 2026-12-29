// Release pin (D-08): every version a guide page states equals the tag in
// data/release.yaml, the same tag `make guide-binary` stamps into the binary the
// runner substitutes for the download step. A page that says one version while
// the stamped binary says another fails the page's own `./gaia version` check;
// this test fails earlier and names the page. The Ansible inventories install the
// same version; `make release-pins` moves all of them together.
//
// The same target moves the `REF=` line of every example download, in the guides
// and in the language skills, from `main` to the release tag (D-27). A skill it
// changes gets the next patch version and a changelog entry, so that the release
// passes the version check of CI (D-18).
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { cp, mkdtemp, readdir, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import { parse as parseYaml } from 'yaml'
import { checkSkillVersions } from '../scripts/check-skill-versions.mjs'
import { runnableBlocks } from '../scripts/lib/extract-commands.mjs'
import { SKILLS, sourceOf, versionSentencesOf, versionsOf } from '../scripts/lib/skills.mjs'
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

/**
 * The `REF=` of every block that downloads an example, one entry per line; a
 * download block without such a line has one entry with no value.
 *
 * @returns {{where: string, value: string | undefined}[]}
 */
export function downloadRefs(blocks) {
  const out = []
  for (const b of blocks) {
    if (!/^# step: download\b.*\bexample\//m.test(b.code)) continue
    const where = `${b.file}:${b.line}`
    const values = [...b.code.matchAll(/^\s*REF=(.*)$/gm)].map((m) => m[1])
    for (const value of values.length > 0 ? values : [undefined]) out.push({ where, value })
  }
  return out
}

const describeRef = (r) => `${r.where} ${r.value === undefined ? 'has no REF= line' : `says REF=${r.value}`}`

/** What is wrong with the download refs: they must all be `main` or all the released tag, and there must be one. */
export function refProblems(refs, tag) {
  if (refs.length === 0) return ['no download block of an example was found']
  const problems = refs.filter((r) => r.value !== 'main' && r.value !== tag).map((r) => `${describeRef(r)}, want main or ${tag}`)
  if (new Set(refs.map((r) => r.value)).size > 1) problems.push(`the downloads differ: ${refs.map(describeRef).join('; ')}`)
  return problems
}

/** The pages and skills of a tree that can download an example, as paths relative to it. */
async function refSources(root) {
  const found = []
  for (const dir of ['apps/docs/content', 'apps/docs/test/guides']) {
    for (const file of await readdir(path.join(root, dir), { recursive: true })) {
      if (file.endsWith('.md')) found.push(path.join(dir, file))
    }
  }
  return [...found.sort(), ...SKILLS.map(sourceOf)]
}

async function refsOf(root) {
  const refs = []
  for (const rel of await refSources(root)) {
    refs.push(...downloadRefs(runnableBlocks(await readFile(path.join(root, rel), 'utf8'), rel)))
  }
  return refs
}

test('the helper reports a stray ref, a mix of refs, a block without one and no block at all', () => {
  const block = (file, ref) => ({ file, line: 1, code: `cd ~\n# Requires: none\n# step: download example/x=./x\n${ref}` })
  const problems = (...blocks) => refProblems(downloadRefs(blocks), 'v1.2.3')
  assert.deepEqual(problems(block('a.md', 'REF=main'), block('b.md', 'REF=main')), [])
  assert.deepEqual(problems(block('a.md', 'REF=v1.2.3'), block('b.md', 'REF=v1.2.3')), [])
  assert.deepEqual(problems(block('a.md', 'REF=main'), block('b.md', 'REF=v1.2.3')), ['the downloads differ: a.md:1 says REF=main; b.md:1 says REF=v1.2.3'])
  assert.deepEqual(problems(block('a.md', 'REF=develop')), ['a.md:1 says REF=develop, want main or v1.2.3'])
  assert.deepEqual(problems(block('a.md', 'true')), ['a.md:1 has no REF= line, want main or v1.2.3'])
  assert.deepEqual(problems({ file: 'a.md', line: 1, code: 'cd ~\n# Requires: none\nREF=develop' }), ['no download block of an example was found'])
})

test('the committed guides and skills all download from main, or all from the released tag', async () => {
  const refs = await refsOf(REPO_ROOT)
  assert.deepEqual(refProblems(refs, await readTag()), [])
  // Three guides and three language skills.
  assert.ok(refs.length >= 6, `only ${refs.length} downloads found`)
})

/** A scratch copy of everything the script may change, and of examples/, which it must not. */
async function copiedTree(t) {
  const root = await mkdtemp(path.join(tmpdir(), 'gaia-pins-'))
  t.after(() => rm(root, { recursive: true, force: true }))
  for (const p of ['apps/docs/data', 'apps/docs/content', 'apps/docs/test/guides', 'deploy/ansible/inventories', '.claude/skills', 'examples']) {
    await cp(path.join(REPO_ROOT, p), path.join(root, p), { recursive: true })
  }
  const script = path.join(REPO_ROOT, 'scripts', 'set-release-pins.sh')
  return {
    root,
    run: (version) => spawnSync('bash', [script, version], { env: { ...process.env, RELEASE_PINS_ROOT: root }, encoding: 'utf8' }),
    read: (p) => readFile(path.join(root, p), 'utf8'),
    edit: async (p, change) => writeFile(path.join(root, p), change(await readFile(path.join(root, p), 'utf8')), 'utf8')
  }
}

const GO_PAGE = 'apps/docs/content/integrations/go.md'
const GO_SKILL = '.claude/skills/consuming-gaia-secrets-go/SKILL.md'
const setRef = (ref) => (text) => text.replace(/^REF=.*$/gm, `REF=${ref}`)

const SKILL_INDEX = 'apps/docs/content/skills/index.md'
const skillPage = (skill) => `apps/docs/content/skills/${skill.name}.md`
const LANGUAGE_SKILLS = SKILLS.filter((skill) => skill.example)
const nextPatch = (version) => version.replace(/\d+$/, (patch) => String(Number(patch) + 1))
/** A skill file as the release script leaves its header. */
const bumpHeader = (text) => text.replace(/^  version: "(.*)"$/m, (_, version) => `  version: "${nextPatch(version)}"`)

/** A copy with every download on `ref`, whatever the committed pages say today. */
async function treeOn(t, ref) {
  const tree = await copiedTree(t)
  for (const rel of await refSources(tree.root)) await tree.edit(rel, setRef(ref))
  return tree
}

/** Everything the script may change, to show that a refusal changed none of it. */
async function snapshot(tree) {
  const files = [...(await refSources(tree.root)), 'apps/docs/data/release.yaml', 'deploy/ansible/inventories/production/group_vars/all.yml']
  return Object.fromEntries(await Promise.all(files.map(async (rel) => [rel, await tree.read(rel)])))
}

test('release-pins moves every example download from main to the tag, and on to the next tag', async (t) => {
  const tree = await treeOn(t, 'main')
  const before = await snapshot(tree)
  const downloading = Object.keys(before).filter((rel) => /^# step: download example\//m.test(before[rel]))
  assert.ok(downloading.length >= 6, downloading.join(', '))
  const expected = { ...before }
  for (const version of ['1.2.3', '1.2.4']) {
    const result = tree.run(version)
    assert.equal(result.status, 0, result.stderr)
    const refs = await refsOf(tree.root)
    assert.ok(refs.length >= 6, `only ${refs.length} downloads found`)
    assert.deepEqual(refs.map((r) => r.value), refs.map(() => `v${version}`))
    // The REF line is the only change to a page that downloads an example; a
    // skill also gets its next patch version.
    for (const rel of downloading) {
      expected[rel] = setRef(`v${version}`)(expected[rel])
      if (rel.endsWith('SKILL.md')) expected[rel] = bumpHeader(expected[rel])
      assert.equal(await tree.read(rel), expected[rel], rel)
    }
  }
})

test('release-pins leaves REF= outside a download block, examples/ and every client version as they were', async (t) => {
  const tree = await treeOn(t, 'main')
  const extra = '\nREF=main in prose.\n\n```sh\ncd ~\n# Requires: none\nREF=main\n```\n'
  const before = {}
  for (const rel of [GO_PAGE, GO_SKILL]) {
    await tree.edit(rel, (text) => text + extra)
    before[rel] = await tree.read(rel)
  }
  const result = tree.run('1.2.3')
  assert.equal(result.status, 0, result.stderr)
  for (const [rel, text] of Object.entries(before)) {
    // Only the first REF=main, the one in the download block, moved.
    const moved = text.replace(/^REF=main$/m, 'REF=v1.2.3')
    assert.equal(await tree.read(rel), rel === GO_SKILL ? bumpHeader(moved) : moved, rel)
  }
  for (const file of await readdir(path.join(REPO_ROOT, 'examples'), { recursive: true, withFileTypes: true })) {
    if (!file.isFile()) continue
    const rel = path.relative(REPO_ROOT, path.join(file.parentPath, file.name))
    assert.equal(await tree.read(rel), await readFile(path.join(REPO_ROOT, rel), 'utf8'), rel)
  }
})

function git(cwd, ...args) {
  const result = spawnSync('git', ['-c', 'user.name=t', '-c', 'user.email=t@example.test', '-c', 'commit.gpgsign=false', ...args], { cwd, encoding: 'utf8' })
  assert.equal(result.status, 0, result.stderr)
}

/** Every file of the skills: the sources, their pages and the index. */
async function skillFiles(tree) {
  const files = [...SKILLS.map(sourceOf), ...SKILLS.map(skillPage), SKILL_INDEX]
  return Object.fromEntries(await Promise.all(files.map(async (rel) => [rel, await tree.read(rel)])))
}

const changelogOf = (page) => page.split('\n## Changelog\n')[1]

/** The page, the index and the changelog of `skill` state `version`, added to the `before` files by release `tag`. */
async function assertBumped(tree, skill, before, version, tag) {
  const base = before[sourceOf(skill)].match(/^  requires-base: "(.*)"$/m)[1]
  assert.deepEqual(await versionsOf(tree.root, skill), { version, requiresBase: base }, skill.name)
  const sentences = versionSentencesOf({ ...skill, version, requiresBase: base })
  const old = versionSentencesOf({ ...skill, version: (before[sourceOf(skill)].match(/^  version: "(.*)"$/m)[1]), requiresBase: base })

  const page = await tree.read(skillPage(skill))
  const entry = `\n### ${version}\n\nThe example code is taken from ${tag}.\n`
  assert.equal(changelogOf(page), entry + changelogOf(before[skillPage(skill)]), `${skill.name}: one entry on top`)
  assert.equal(
    page.split('\n## Changelog\n')[0],
    before[skillPage(skill)].split('\n## Changelog\n')[0].replace(`\n${old}\n`, `\n${sentences}\n`),
    `${skill.name}: the version sentences moved, and nothing else above the changelog`
  )
  const item = (text) => text.split('\n').find((line) => line.startsWith(`- [${skill.name}]`))
  assert.ok(item(await tree.read(SKILL_INDEX)).endsWith(`. ${sentences}`), item(await tree.read(SKILL_INDEX)))
}

test('release-pins gives each skill it changes a patch version and a changelog entry, and the version check passes', async (t) => {
  const tree = await treeOn(t, 'main')
  git(tree.root, 'init', '-q')
  git(tree.root, 'add', '.')
  git(tree.root, 'commit', '-q', '-m', 'before the release')
  const before = await skillFiles(tree)

  const result = tree.run('1.2.3')
  assert.equal(result.status, 0, result.stderr)
  assert.equal(LANGUAGE_SKILLS.length, 3)
  for (const skill of LANGUAGE_SKILLS) {
    const version = nextPatch((before[sourceOf(skill)].match(/^  version: "(.*)"$/m)[1]))
    await assertBumped(tree, skill, before, version, 'v1.2.3')
    assert.ok(result.stdout.includes(skillPage(skill)), result.stdout)
  }
  const after = await skillFiles(tree)
  // The base skill downloads no example, so the release does not change it.
  for (const rel of [sourceOf(SKILLS[0]), skillPage(SKILLS[0])]) assert.equal(after[rel], before[rel], rel)
  const baseItem = (text) => text.split('\n').find((line) => line.startsWith(`- [${SKILLS[0].name}]`))
  assert.equal(baseItem(after[SKILL_INDEX]), baseItem(before[SKILL_INDEX]))

  assert.deepEqual(await checkSkillVersions({ root: tree.root, base: 'HEAD' }), [])

  const again = tree.run('1.2.3')
  assert.equal(again.status, 0, again.stderr)
  assert.deepEqual(await skillFiles(tree), after, 'a second run with the same version changed a skill')
})

test('release-pins counts the patch part as a number', async (t) => {
  const tree = await treeOn(t, 'main')
  const skill = LANGUAGE_SKILLS[0]
  const from = (await versionsOf(tree.root, skill)).version
  await tree.edit(sourceOf(skill), (text) => text.replace(`  version: "${from}"`, '  version: "2.3.9"'))
  await tree.edit(skillPage(skill), (text) => text.replace(`\nVersion ${from}.`, '\nVersion 2.3.9.'))
  await tree.edit(SKILL_INDEX, (text) =>
    text.split('\n').map((line) => (line.startsWith(`- [${skill.name}]`) ? line.replace(` Version ${from}.`, ' Version 2.3.9.') : line)).join('\n')
  )
  const before = await skillFiles(tree)
  const result = tree.run('1.2.3')
  assert.equal(result.status, 0, result.stderr)
  await assertBumped(tree, skill, before, '2.3.10', 'v1.2.3')
})

for (const [what, rel, change] of [
  ['a skill without a version line', GO_SKILL, (text) => text.replace(/^  version: .*\n/m, '')],
  ['a skill page without a changelog', skillPage(LANGUAGE_SKILLS[0]), (text) => text.replace('## Changelog', '## History')],
  ['a skill page without its version sentence', skillPage(LANGUAGE_SKILLS[0]), (text) => text.replace(/^Version .*\n/m, '')],
  ['a skills index without the version of a skill', SKILL_INDEX, (text) => text.replace(/^(- \[consuming-gaia-secrets-go\].*) Version .*$/m, '$1')]
]) {
  test(`release-pins names ${what}, and changes nothing`, async (t) => {
    const tree = await treeOn(t, 'main')
    const original = await tree.read(rel)
    await tree.edit(rel, change)
    assert.notEqual(await tree.read(rel), original, 'the case changes the file')
    const before = await snapshot(tree)
    const result = tree.run('1.2.3')
    assert.notEqual(result.status, 0, `accepted ${what}`)
    assert.ok(result.stderr.includes(rel), result.stderr)
    assert.deepEqual(await snapshot(tree), before)
  })
}

test('release-pins names the pages and skills whose refs differ, and changes nothing', async (t) => {
  const tag = await readTag()
  const tree = await treeOn(t, 'main')
  await tree.edit(GO_SKILL, setRef(tag))
  const before = await snapshot(tree)
  const result = tree.run('1.2.3')
  assert.notEqual(result.status, 0, 'a mix of refs was accepted')
  assert.ok(result.stderr.includes(`${GO_SKILL}: REF=${tag}`), result.stderr)
  assert.ok(result.stderr.includes(`${GO_PAGE}: REF=main`), result.stderr)
  assert.deepEqual(await snapshot(tree), before)
})

for (const [what, change, named] of [
  ['a ref that is neither main nor the released tag', setRef('develop'), `${GO_PAGE}: REF=develop`],
  ['a download block without a REF= line', (text) => text.replace(/^REF=.*\n/m, ''), `${GO_PAGE}: no REF= line`]
]) {
  test(`release-pins names ${what}, and changes nothing`, async (t) => {
    const tree = await treeOn(t, 'main')
    await tree.edit(GO_PAGE, change)
    const before = await snapshot(tree)
    const result = tree.run('1.2.3')
    assert.notEqual(result.status, 0, `accepted: ${named}`)
    assert.ok(result.stderr.includes(named), result.stderr)
    assert.deepEqual(await snapshot(tree), before)
  })
}

test('release-pins fails when no download block of an example is found', async (t) => {
  const tree = await treeOn(t, 'main')
  for (const rel of await refSources(tree.root)) await tree.edit(rel, (text) => text.replace(/^# step: download example\/.*\n/gm, ''))
  const before = await snapshot(tree)
  const result = tree.run('1.2.3')
  assert.notEqual(result.status, 0, 'a tree without a download was accepted')
  assert.match(result.stderr, /no example download/)
  assert.deepEqual(await snapshot(tree), before)
})

test('make release-pins moves every pin, and only the pins', async (t) => {
  const { run, read } = await copiedTree(t)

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
