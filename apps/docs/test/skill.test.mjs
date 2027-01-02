// The agent skill is part of the docs site (D-21): a raw file at a stable URL
// held by the manifest, listed in llms.txt, with a page that installs it.
import assert from 'node:assert/strict'
import { execFile, execFileSync } from 'node:child_process'
import { mkdir, mkdtemp, readdir, readFile, rm, stat, writeFile } from 'node:fs/promises'
import { createServer } from 'node:http'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { promisify } from 'node:util'
import { parse as parseYaml } from 'yaml'
// Namespace imports: a symbol that does not exist yet fails inside the test
// that uses it, never as a load error for the whole file.
import * as surface from '../scripts/build-agent-surface.mjs'
import * as urls from '../scripts/check-urls.mjs'
import * as lib from '../scripts/lib/extract-commands.mjs'
import * as runner from '../scripts/run-guide.mjs'
import * as list from '../scripts/lib/skills.mjs'

const HOST = 'https://docs.example.test'
const VERSION = 'v1.2.3'
const COMMIT = '0123456789abcdef'
const SKILL = `---\nname: consuming-gaia-secrets\ndescription: Fixture skill.\nmetadata:\n  version: "1.0.0"\n---\n\n# Consuming Gaia Secrets\n\nBody with a trailing space \nand no final newline`

const front = (title) => `---\ntitle: ${JSON.stringify(title)}\ndescription: ${JSON.stringify(`About ${title}`)}\n---\n\nBody.\n`

const CONTENT = {
  'index.mdx': front('Home'),
  'skills/index.md': front('Agent skills'),
  'skills/consuming-gaia-secrets.md': front('consuming-gaia-secrets')
}

const skillText = (name) => SKILL.replace('name: consuming-gaia-secrets', `name: ${name}`)

async function writeSkill(root, name) {
  const file = path.join(root, '.claude', 'skills', name, 'SKILL.md')
  await mkdir(path.dirname(file), { recursive: true })
  await writeFile(file, skillText(name), 'utf8')
}

// The fixture's skill folder holds these skills and no other.
async function onlySkills(root, skills) {
  await rm(path.join(root, '.claude'), { recursive: true, force: true })
  for (const skill of skills) await writeSkill(root, skill.name)
}

// A docs tree, the HTML the site would build for it, and a fixture file for every listed skill.
async function fixture(t, { manifest, reserved = '# reserved\n/mcp\n' } = {}) {
  const root = await mkdtemp(path.join(tmpdir(), 'gaia-skill-'))
  t.after(() => rm(root, { recursive: true, force: true }))
  const docsDir = path.join(root, 'docs')
  const outDir = path.join(docsDir, 'out')
  await mkdir(outDir, { recursive: true })
  const html = { 'index.mdx': 'index.html', 'skills/index.md': 'skills.html', 'skills/consuming-gaia-secrets.md': 'skills/consuming-gaia-secrets.html' }
  for (const [rel, text] of Object.entries(CONTENT)) {
    const file = path.join(docsDir, 'content', rel)
    await mkdir(path.dirname(file), { recursive: true })
    await writeFile(file, text, 'utf8')
    const page = path.join(outDir, html[rel])
    await mkdir(path.dirname(page), { recursive: true })
    await writeFile(page, '<html></html>', 'utf8')
  }
  await writeFile(path.join(outDir, '404.html'), '<html></html>', 'utf8')
  for (const skill of list.SKILLS) await writeSkill(root, skill.name)
  if (manifest !== undefined) await writeFile(path.join(docsDir, 'urls.manifest'), `# header\n${manifest.join('\n')}\n`, 'utf8')
  await writeFile(path.join(docsDir, 'redirects.txt'), '', 'utf8')
  await writeFile(path.join(docsDir, 'reserved-prefixes.txt'), reserved, 'utf8')
  return { root, docsDir, outDir }
}

const build = (fx, extra = {}) =>
  surface.buildAgentSurface({ docsDir: fx.docsDir, outDir: fx.outDir, skillsRoot: fx.root, host: HOST, version: VERSION, commit: COMMIT, ...extra })

const PAGES = ['/', '/skills', '/skills/consuming-gaia-secrets']

const BASE = 'consuming-gaia-secrets'
const llmsLines = async (fx) => (await readFile(path.join(fx.outDir, 'llms.txt'), 'utf8')).split('\n')

test('every listed skill has one raw URL, the base skill first, each a lowercase manifest-shaped path', () => {
  assert.equal(urls.RAW_URLS[0], `/skills/${BASE}/skill.md`)
  assert.deepEqual(urls.RAW_URLS, list.SKILLS.map((skill) => `/skills/${skill.name}/skill.md`))
  for (const url of urls.RAW_URLS) assert.match(url, /^\/[a-z0-9._/-]*$/)
})

// --- the one list (D-21, AGENT-05) ---

const TWO = [
  { name: BASE, title: BASE, description: 'Base description.' },
  { name: `${BASE}-aa`, title: `${BASE}-aa`, description: 'Second description.', example: 'examples/aa' }
]

test('the list yields the raw URLs, source paths, page paths and llms.txt lines, in list order', async (t) => {
  assert.deepEqual(TWO.map(list.rawUrlOf), [`/skills/${BASE}/skill.md`, `/skills/${BASE}-aa/skill.md`])
  assert.deepEqual(TWO.map(list.sourceOf), [`.claude/skills/${BASE}/SKILL.md`, `.claude/skills/${BASE}-aa/SKILL.md`])
  assert.deepEqual(TWO.map(list.pageUrlOf), [`/skills/${BASE}`, `/skills/${BASE}-aa`])
  const versioned = (skill) => ({ ...skill, version: '1.0.0' })
  assert.deepEqual(TWO.map((skill) => list.llmsLineOf(versioned(skill), HOST)), [
    `- [${BASE} skill](${HOST}/skills/${BASE}/skill.md): Base description. (version 1.0.0)`,
    `- [${BASE}-aa skill](${HOST}/skills/${BASE}-aa/skill.md): Second description. (version 1.0.0)`
  ])
  // The order is the list's, not the alphabet's: reversed, the lines are reversed.
  const fx = await fixture(t)
  const reversed = [...TWO].reverse()
  await onlySkills(fx.root, reversed)
  await build(fx, { skills: reversed })
  assert.deepEqual(
    (await llmsLines(fx)).filter((line) => line.includes('/skill.md)')),
    reversed.map((skill) => list.llmsLineOf(versioned(skill), HOST))
  )
})

test('the list starts with the base skill, its llms.txt line ends with its version, and names each skill once', () => {
  assert.equal(
    list.llmsLineOf({ ...list.SKILLS[0], version: '1.2.3' }, HOST),
    `- [${BASE} skill](${HOST}/skills/${BASE}/skill.md): Agent skill: install into .claude/skills/${BASE}/SKILL.md (version 1.2.3)`
  )
  assert.equal(new Set(list.SKILLS.map((skill) => skill.name)).size, list.SKILLS.length)
})

test('a duplicate name, a listed skill without a file and an unlisted skill directory each fail', async (t) => {
  const fx = await fixture(t)
  await onlySkills(fx.root, TWO)
  assert.deepEqual(await list.skillProblems(fx.root, TWO), [])
  for (const [skills, wanted] of [
    [[...TWO, TWO[1]], new RegExp(`${BASE}-aa is listed twice`)],
    [[...TWO, { name: `${BASE}-zz` }], new RegExp(`${BASE}-zz/SKILL\\.md does not exist.*/skills/${BASE}-zz/skill\\.md`)],
    [[TWO[0]], new RegExp(`\\.claude/skills/${BASE}-aa is not in the list`)]
  ]) {
    const problems = await list.skillProblems(fx.root, skills)
    assert.equal(problems.length, 1, problems.join('\n'))
    assert.match(problems[0], wanted)
    await assert.rejects(build(fx, { skills }), wanted)
  }
  // Another project's skill in the same folder is none of this list's business.
  await writeSkill(fx.root, 'something-else')
  assert.deepEqual(await list.skillProblems(fx.root, TWO), [])
})

test('every skill directory of this repository is listed, and every listed skill has its file', async () => {
  assert.ok(list.SKILLS.length > 0)
  assert.deepEqual(await list.skillProblems(path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..', '..')), [])
})

test('D-21: the build writes every skill file byte-identical to its raw URL path, frontmatter first', async (t) => {
  const fx = await fixture(t)
  await build(fx)
  for (const skill of list.SKILLS) {
    const written = await readFile(path.join(fx.outDir, list.rawUrlOf(skill).slice(1)))
    assert.equal(Buffer.compare(written, Buffer.from(skillText(skill.name), 'utf8')), 0, skill.name)
    assert.equal(written.toString('utf8').split('\n')[0], '---')
  }
})

test('D-21: llms.txt has one line per raw skill, under the Skills section, in list order', async (t) => {
  const fx = await fixture(t)
  await build(fx)
  const index = await readFile(path.join(fx.outDir, 'llms.txt'), 'utf8')
  const section = index.split('\n## ').find((s) => s.startsWith('Skills\n')) ?? ''
  const wanted = list.SKILLS.map((skill) => list.llmsLineOf({ ...skill, version: '1.0.0' }, HOST))
  assert.deepEqual(section.split('\n').filter((line) => line.includes('/skill.md)')), wanted)
  assert.equal(index.split('\n').filter((line) => line.includes('/skill.md)')).length, list.SKILLS.length)
})

test('D-21: a missing skill file fails the build instead of shipping a site without it', async (t) => {
  const fx = await fixture(t)
  await rm(path.join(fx.root, '.claude', 'skills', BASE, 'SKILL.md'))
  await assert.rejects(build(fx), /SKILL\.md does not exist/)
})

test('D-23: checkUrls names the raw skill URL when the manifest lacks it, and is clean with it', async (t) => {
  const without = await fixture(t, { manifest: PAGES })
  const errors = await urls.checkUrls({ docsDir: without.docsDir, outDir: without.outDir })
  assert.ok(errors.some((e) => e.includes(urls.RAW_URLS[0])), errors.join('\n'))
  const withRaw = await fixture(t, { manifest: [...PAGES, ...urls.RAW_URLS].sort() })
  assert.deepEqual(await urls.checkUrls({ docsDir: withRaw.docsDir, outDir: withRaw.outDir }), [])
})

test('D-23: urls:update appends the raw skill URL together with the pages', async (t) => {
  const fx = await fixture(t, { manifest: ['/'] })
  const added = await urls.writeManifest({ docsDir: fx.docsDir, outDir: fx.outDir })
  assert.ok(added.includes(urls.RAW_URLS[0]), added.join('\n'))
  assert.deepEqual(await urls.checkUrls({ docsDir: fx.docsDir, outDir: fx.outDir }), [])
})

test('D-23: a manifest line for the raw skill URL does not trip rule 1 (it is published, though not a page)', async (t) => {
  const fx = await fixture(t, { manifest: [...PAGES, ...urls.RAW_URLS].sort() })
  const errors = await urls.checkUrls({ docsDir: fx.docsDir, outDir: fx.outDir })
  assert.equal(errors.filter((e) => e.startsWith('rule 1')).length, 0, errors.join('\n'))
})

test('the summary sentence names the new sections and still ends with the troubleshooting clause', () => {
  for (const word of ['quickstart', 'concepts', 'Docker Compose, systemd and Ansible', 'integrations for Go, Rust/Actix and Next.js', 'consuming-gaia-secrets agent skill']) {
    assert.ok(surface.SUMMARY.includes(word), `${word}: ${surface.SUMMARY}`)
  }
  assert.ok(surface.SUMMARY.endsWith('and troubleshooting for Gaia error messages and gaia doctor checks.'), surface.SUMMARY)
})

// --- the committed skill and its page (D-21, D-22) ---

const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const repoRoot = path.resolve(appDir, '..', '..')
const SKILL_FILE = path.join(repoRoot, '.claude', 'skills', BASE, 'SKILL.md')
const committed = (skill) => readFile(path.join(repoRoot, list.sourceOf(skill)), 'utf8')

const defaultHost = async () => JSON.parse(await readFile(path.join(appDir, 'generated', 'site.json'), 'utf8')).defaultDocsHost
const manifestUrls = async () => new Set(urls.parseManifest(await readFile(path.join(appDir, 'urls.manifest'), 'utf8')).urls.map((u) => u.url))

test('D-22: every committed skill has the frontmatter Claude Code reads', async () => {
  for (const skill of list.SKILLS) {
    const text = await committed(skill)
    assert.equal(text.split('\n')[0], '---', skill.name)
    const header = text.split('\n---\n', 1)[0]
    assert.ok(header.split('\n').includes(`name: ${skill.name}`), skill.name)
    assert.match(header, /^description: \S/m, skill.name)
  }
})

// The one address outside the docs a language skill may hold: the archive its
// download block fetches. Its variable is set on the line above the download.
const ARCHIVE_URL = 'https://github.com/stain-win/gaia/archive/$REF.tar.gz'

// Every absolute URL of `text` that is neither a docs URL of the manifest nor in
// `others`. A URL ends at whitespace, a closing bracket or quote; sentence
// punctuation after it is not part of it.
function urlProblems(text, { host, manifest, others = [] }) {
  return [...text.matchAll(/https?:\/\/[^\s)`'"<>]+/g)]
    .map((m) => m[0].replace(/[.,;:]+$/, ''))
    .filter((url) => !others.includes(url))
    .filter((url) => !url.startsWith(`${host}/`) || !manifest.has(url.slice(host.length).replace(/\.md$/, '')))
}

test('D-22: every absolute URL in a skill is a published docs URL, or the archive in a language skill', async () => {
  const host = await defaultHost()
  const manifest = await manifestUrls()
  for (const skill of list.SKILLS) {
    const text = await committed(skill)
    assert.ok(text.includes(`${host}/`), `${skill.name} links the docs`)
    assert.deepEqual(urlProblems(text, { host, manifest, others: skill.example ? [ARCHIVE_URL] : [] }), [], skill.name)
  }
})

test('the URL rule rejects a look-alike host, another archive and an unpublished page', async () => {
  const host = await defaultHost()
  const manifest = await manifestUrls()
  const problems = (url) => urlProblems(`See ${url} for more.`, { host, manifest, others: [ARCHIVE_URL] })
  for (const bad of [
    `${host}.evil.test/concepts`,
    `${host}/no-such-page`,
    'https://github.com/stain-win-x/gaia/archive/$REF.tar.gz',
    'https://github.com/stain-win/gaia/archive/main.tar.gz',
    'http://example.com/install.sh'
  ]) {
    assert.deepEqual(problems(bad), [bad], bad)
  }
  for (const good of [`${host}/concepts`, `${host}/concepts.md`, ARCHIVE_URL]) assert.deepEqual(problems(good), [], good)
})

// --- the language skills (D-18, D-20, D-22) ---

test('D-20: a language skill points to the base skill by its published URL and is shorter than it', async () => {
  const host = await defaultHost()
  const base = await committed(list.SKILLS[0])
  const languages = list.SKILLS.filter((skill) => skill.example)
  assert.ok(languages.length > 0, 'no language skill is listed')
  for (const skill of languages) {
    const text = await committed(skill)
    assert.ok(text.includes(`${host}${list.pageUrlOf(list.SKILLS[0])}`), `${skill.name} names the base skill's URL`)
    assert.ok(text.split('\n').length < base.split('\n').length, `${skill.name} is shorter than the base skill`)
  }
})

test('D-22: every listed skill is the source of a guide spec, and a language skill runs after the base skill', async () => {
  const specs = await runner.loadSpecs()
  for (const skill of list.SKILLS) {
    const spec = specs.find((s) => s.sourcePath === path.join(repoRoot, list.sourceOf(skill)))?.spec
    assert.ok(spec, `${skill.name} has no guide spec, so CI runs none of its commands`)
    if (!skill.example) continue
    assert.deepEqual(spec.after, ['skill'], skill.name)
    assert.equal(spec.client?.dir, '~/gaia-compose/my-service', `${skill.name}: the project built on the client`)
  }
})

// The download a language skill runs is the guide's, into my-service: same archive, same REF, same refusal.
test('a language skill downloads its example as the guide does, into my-service', async () => {
  const specs = await runner.loadSpecs()
  for (const skill of list.SKILLS.filter((s) => s.example)) {
    const name = path.posix.basename(skill.example)
    const step = (code, dest) => code.split('\n')[2] === `# step: download example/${name}=./${dest}`
    let guide
    for (const { sourcePath } of specs) {
      const blocks = lib.runnableBlocks(await readFile(sourcePath, 'utf8'), path.basename(sourcePath))
      guide ??= blocks.find((b) => step(b.code, name))
    }
    assert.ok(guide, `a guide downloads examples/${name}`)
    const own = lib.runnableBlocks(await committed(skill), 'SKILL.md').find((b) => step(b.code, 'my-service'))
    assert.ok(own, `${skill.name} downloads its example into my-service`)
    const moved = guide.code
      .split('\n')
      .slice(3)
      .join('\n')
      .replaceAll(`-e ${name} `, '-e my-service ')
      .replaceAll(`./${name}`, './my-service')
    assert.equal(own.code.split('\n').slice(3).join('\n'), moved)
  }
})

// --- the triggers (D-19) ---

const headerOf = async (skill) => parseYaml((await committed(skill)).split('\n---\n', 1)[0])
const descriptionOf = async (skill) => (await headerOf(skill)).description
const firstSentence = (text) => text.split(/(?<=\.)\s/)[0]

// The word of its stack that each language skill's trigger must hold.
const STACKS = {
  'consuming-gaia-secrets-go': /\bGo service\b/,
  'consuming-gaia-secrets-rust-actix': /\bRust or Actix service\b/,
  'consuming-gaia-secrets-nextjs': /\bNext\.js app\b/
}

const newer = (a, b) => a.localeCompare(b, 'en', { numeric: true }) > 0

// Never a top-level `version`: some installers refuse a header that has one.
test('D-17: a skill header holds name, description and its quoted versions, and nothing else', async () => {
  for (const skill of list.SKILLS) {
    const header = await headerOf(skill)
    assert.deepEqual(Object.keys(header), ['name', 'description', 'metadata'], skill.name)
    const keys = skill.example ? ['version', 'requires-base'] : ['version']
    assert.deepEqual(Object.keys(header.metadata), keys, skill.name)
    const lines = (await committed(skill)).split('\n---\n', 1)[0].split('\n')
    for (const key of keys) {
      const quoted = new RegExp(`^  ${key}: "\\d+\\.\\d+\\.\\d+"$`)
      assert.ok(lines.some((line) => quoted.test(line)), `${skill.name}: ${key} is a quoted x.y.z string`)
    }
    if (!skill.example) continue
    const base = (await headerOf(list.SKILLS[0])).metadata.version
    assert.ok(!newer(header.metadata['requires-base'], base), `${skill.name} needs a base skill newer than ${base}`)
  }
})

test('D-19: each language skill names its own stack, the base skill the shared steps', async () => {
  const base = await descriptionOf(list.SKILLS[0])
  for (const step of ['registering', 'policy', 'importing', 'mounting', '"permission denied"', '"no such file', 'gRPC']) {
    assert.ok(base.includes(step), `the base description names ${step}`)
  }
  assert.ok(base.includes('for connect code in Go, Rust/Actix or Next.js use the matching language skill together with it'), base)
  for (const skill of list.SKILLS.filter((s) => s.example)) {
    const description = await descriptionOf(skill)
    assert.match(description, STACKS[skill.name], skill.name)
    for (const [other, stack] of Object.entries(STACKS)) {
      if (other !== skill.name) assert.doesNotMatch(description, stack, `${skill.name} competes with ${other}`)
    }
  }
})

test('D-19: no two skill descriptions share a first sentence', async () => {
  const sentences = await Promise.all(list.SKILLS.map(async (skill) => firstSentence(await descriptionOf(skill))))
  assert.equal(new Set(sentences).size, list.SKILLS.length, sentences.join('\n'))
})

// .claude/CLAUDE.md repeats this line in a table cell, unquoted (D-30).
test('D-30: the base description is one plain line that fits a table cell', async () => {
  const line = (await committed(list.SKILLS[0])).match(/^description: (.*)$/m)[1]
  assert.equal(line, await descriptionOf(list.SKILLS[0]), 'the line is the value, unquoted')
  assert.doesNotMatch(line, /\||: /)
})

test('D-19: the base skill and every language skill link each other', async () => {
  const host = await defaultHost()
  const linksTo = (text, skill) => new RegExp(`${host}${list.pageUrlOf(skill)}(?![a-z0-9-])`).test(text)
  const base = await committed(list.SKILLS[0])
  for (const skill of list.SKILLS.filter((s) => s.example)) {
    assert.ok(linksTo(base, skill), `the base skill links ${skill.name}`)
    assert.ok(linksTo(await committed(skill), list.SKILLS[0]), `${skill.name} links the base skill`)
  }
})

// --- order (AGENT-05) ---

test('the sidebar and the index page follow the order of the list', async () => {
  const meta = (await import('../content/skills/_meta.js')).default
  assert.deepEqual(Object.keys(meta), ['index', ...list.SKILLS.map((skill) => skill.name)])
  const index = await readFile(path.join(appDir, 'content', 'skills', 'index.md'), 'utf8')
  assert.deepEqual(
    [...index.matchAll(/^- \[[^\]]+\]\((\/skills\/[a-z0-9-]+)\)/gm)].map((m) => m[1]),
    list.SKILLS.map(list.pageUrlOf)
  )
})

test('D-21: each skill page installs its skill to exactly the path Claude Code reads, from the raw URL', async () => {
  const host = await defaultHost()
  for (const skill of list.SKILLS) {
    const page = await readFile(path.join(appDir, 'content', 'skills', `${skill.name}.md`), 'utf8')
    assert.ok(page.includes(`\ntitle: ${JSON.stringify(skill.title)}\n`), `${skill.name}: the page title is the list's`)
    const commands = [...page.matchAll(/^```sh\n([\s\S]*?)\n```/gm)].map((m) => m[1])
    assert.equal(commands.length, 1, `${skill.name}: one install command`)
    assert.equal(
      commands[0],
      `mkdir -p .claude/skills/${skill.name} && curl -fsSL ${host}${list.rawUrlOf(skill)} -o ${list.sourceOf(skill)}`
    )
    assert.equal(commands[0].split('\n').length, 1, 'a one-line install')
  }
})

// One paste installs them all. `--fail-early` makes curl stop with a non-zero
// exit at the first URL that fails; scripts/verify-site.mjs runs the command.
test('D-20: the index page installs every listed skill with one command, in the list order', async () => {
  const host = await defaultHost()
  const commands = await indexCommands()
  assert.equal(commands.length, 2, 'the install command and the compare command')
  const wanted = ['curl -fsSL --fail-early --create-dirs', ...list.SKILLS.map((skill) => `  -o ${list.sourceOf(skill)} ${host}${list.rawUrlOf(skill)}`)].join(' \\\n')
  assert.equal(commands[0], wanted)
  // scripts/verify-site.mjs never runs the served block: it compares it with this
  // text and runs curl with these arguments, which must be the same command.
  assert.equal(list.installAllCommandOf(list.SKILLS, host), wanted)
  assert.deepEqual(['curl', ...list.installAllArgsOf(list.SKILLS, host)], wanted.split(/\s+/).filter((word) => word !== '\\'))
})

test('D-23: the skills URLs are published and /skills is no longer reserved', async () => {
  const manifest = await manifestUrls()
  for (const url of ['/skills', ...list.SKILLS.map(list.pageUrlOf), ...urls.RAW_URLS]) {
    assert.ok(manifest.has(url), `${url} is in urls.manifest`)
  }
  const reserved = await readFile(path.join(appDir, 'reserved-prefixes.txt'), 'utf8')
  assert.ok(!reserved.split('\n').includes('/skills'))
})

// --- the mount step (D-19): the Compose file the skill writes ---

const OVERLAY = /^cat > compose\.my-service\.yaml <<'EOF'\n([\s\S]*?)\nEOF$/m
const SERVICE_KEYS = ['build', 'user', 'cap_drop', 'security_opt', 'environment', 'volumes', 'ports', 'depends_on', 'restart']
const CLIENT_VARIABLES = ['GAIA_ADDRESS', 'GAIA_CA_CERT', 'GAIA_CLIENT_CERT', 'GAIA_CLIENT_KEY']

const skillBlocks = async () => lib.runnableBlocks(await readFile(SKILL_FILE, 'utf8'), 'SKILL.md')

// The safety rules of the example overlays (test/examples.test.mjs), applied to
// the one the skill writes.
function overlayProblems(text) {
  const doc = parseYaml(text) ?? {}
  const service = doc.services?.['my-service'] ?? {}
  const problems = []
  if (Object.keys(doc).join() !== 'services' || Object.keys(doc.services ?? {}).join() !== 'my-service') {
    problems.push('one service named my-service and nothing else')
  }
  for (const key of Object.keys(service)) {
    if (!SERVICE_KEYS.includes(key)) problems.push(`service key ${key} is not allowed`)
  }
  if (service.build !== './my-service') problems.push('build must be ./my-service')
  if (service.user !== '${GAIA_UID}:${GAIA_GID}') problems.push('user must be the host user and group')
  if (!(service.cap_drop ?? []).includes('ALL')) problems.push('all capabilities must be dropped')
  if (!(service.security_opt ?? []).includes('no-new-privileges:true')) problems.push('no-new-privileges must be set')
  for (const port of service.ports ?? []) {
    const local = typeof port === 'object' ? port.host_ip === '127.0.0.1' : String(port).startsWith('127.0.0.1:')
    if (!local) problems.push(`port ${JSON.stringify(port)} is not bound to loopback`)
  }
  const volumes = service.volumes ?? []
  const [bundle] = volumes
  const ownBundle =
    volumes.length === 1 &&
    bundle.type === 'bind' &&
    bundle.source === './state/creds/my-service' &&
    bundle.read_only === true &&
    bundle.bind?.create_host_path === false
  if (!ownBundle) problems.push('the only volume must be a read-only bind of its own bundle that creates no host path')
  if (Object.keys(service.environment ?? {}).sort().join() !== CLIENT_VARIABLES.join()) {
    problems.push('the environment must be exactly the four GAIA_* variables')
  }
  return problems
}

test('D-19: an executed block writes compose.my-service.yaml and has Compose check it', async () => {
  const block = (await skillBlocks()).find((b) => OVERLAY.test(b.code))
  assert.ok(block, 'an sh block writes compose.my-service.yaml through a quoted heredoc')
  assert.ok(
    block.code.endsWith('docker compose -f compose.yaml -f compose.my-service.yaml config --quiet\necho "compose.my-service.yaml is valid"\n)'),
    block.code
  )
  assert.equal(block.expected?.trim(), 'compose.my-service.yaml is valid')
  assert.deepEqual(overlayProblems(block.code.match(OVERLAY)[1]), [])
})

test('D-19: the overlay rules reject a wider mount, a created host path, kept capabilities, root and a public port', async () => {
  const overlay = (await skillBlocks()).map((b) => b.code.match(OVERLAY)?.[1]).find(Boolean)
  for (const [from, to] of [
    ['source: ./state/creds/my-service', 'source: ./state/creds'],
    ['read_only: true', 'read_only: false'],
    ['create_host_path: false', 'create_host_path: true'],
    ['cap_drop: [ALL]', 'cap_drop: []'],
    ['user: "${GAIA_UID}:${GAIA_GID}"', 'user: "0:0"'],
    ['    restart:', '    ports: ["8080:8080"]\n    restart:']
  ]) {
    assert.ok(overlay.includes(from), from)
    assert.notDeepEqual(overlayProblems(overlay.replace(from, () => to)), [], `${from} -> ${to}`)
  }
})

test('D-19: the skill has no Compose listing left to merge by hand', async () => {
  const text = await readFile(SKILL_FILE, 'utf8')
  assert.doesNotMatch(text, /^```ya?ml/m)
  assert.doesNotMatch(text, /Add the service to/)
})

// --- the failures an agent will meet (D-19, D-26, D-33) ---

const tableRows = (text) => text.split('\n').filter((line) => line.startsWith('|'))
const flat = (text) => text.replace(/\s+/g, ' ')
// Every shell fence, runnable or not, with continuation lines joined.
const shellFences = (text) =>
  [...text.matchAll(/^```(?:sh|bash|shell|console)\n([\s\S]*?)\n```/gm)].map((m) => m[1].replace(/\\\n\s*/g, ' '))
const REVOKE = /\bclients\s+revoke\b/
// Fixes that only weaken the setup: a key mode wider than owner-only, or root.
const WEAKENING = [
  /\bchmod\s+(?:-\S+\s+)*(?!0?[46]00\b)(?:[0-7]{3,4}\b|[ugoa]*[+=][rwxXst]+)/,
  /\buser:\s*["']?(?:root\b|0\b)/,
  /(?:--user|\s-u)[\s=]+["']?(?:root\b|0\b)/,
  /\bsudo\b(?!\s+-u\s+gaia\b)/
]

test('D-19: a locked daemon and a missing or unreadable bundle each have a row with a published troubleshooting link', async () => {
  const host = await defaultHost()
  const manifest = await manifestUrls()
  const rows = tableRows(await readFile(SKILL_FILE, 'utf8'))
  for (const [kind, page] of [
    ['`FAILED_PRECONDITION`', '/troubleshooting/database.unlocked'],
    ['`no such file or directory`', '/troubleshooting/cert.valid'],
    ['`permission denied`', '/troubleshooting/cert.permissions']
  ]) {
    const found = rows.filter((row) => row.startsWith(`| ${kind}`))
    assert.equal(found.length, 1, `one row for ${kind}`)
    assert.ok(found[0].includes(`${host}${page} `), found[0])
    assert.ok(manifest.has(page), `${page} is in urls.manifest`)
  }
  assert.match(rows.find((row) => row.startsWith('| `FAILED_PRECONDITION`')), /`docker compose restart daemon`/)
  // The same row covers what the reference services print and what Compose says when the folder is gone.
  const missing = rows.find((row) => row.startsWith('| `no such file or directory`'))
  for (const words of ['`that file does not exist`', '`bind source path does not exist`']) assert.ok(missing.includes(words), missing)
})

test('D-26, D-33: the certificate rows and the doctor steps send a register command to the cert.valid page instead', async () => {
  const host = await defaultHost()
  const text = await readFile(SKILL_FILE, 'utf8')
  for (const id of ['cert.valid', 'cert.permissions']) {
    const row = tableRows(text).find((line) => line.startsWith(`| \`${id}\` |`))
    assert.ok(row, `a row for ${id}`)
    assert.match(row, /do not run a printed `gaia clients register`/)
    assert.ok(row.includes(`${host}/troubleshooting/cert.valid `), row)
  }
  assert.ok(flat(text).includes('never run a printed `gaia clients register` command'), 'the exception is in the steps too')
})

test('D-26: no advice pairs --force with replacing a bundle', async () => {
  const sentences = flat(await readFile(SKILL_FILE, 'utf8')).split(/(?<=\.) /).filter((s) => s.includes('--force'))
  assert.ok(sentences.some((s) => s.includes('with or without `--force`')), 'the skill says --force does not help')
  for (const sentence of sentences) assert.doesNotMatch(sentence, /replac/i)
})

test('D-26: no shell block in a skill revokes a client', async () => {
  for (const bad of ['gaia clients revoke my-service', 'docker compose run --rm admin clients revoke my-service --yes']) {
    assert.match(shellFences(`\`\`\`sh\n${bad}\n\`\`\``)[0], REVOKE)
  }
  for (const skill of list.SKILLS) {
    const fences = shellFences(await committed(skill))
    assert.ok(fences.length > 0, skill.name)
    for (const code of fences) assert.doesNotMatch(code, REVOKE, skill.name)
  }
})

test('a skill sends a revoked client to the operator before any new registration', async () => {
  for (const skill of list.SKILLS) {
    const rows = (await committed(skill)).split('\n').filter((l) => l.startsWith('|') && l.includes('client has been revoked'))
    assert.ok(rows.length > 0, `${skill.name}: no row for a revoked client`)
    for (const row of rows) {
      const ask = row.indexOf('ask the operator')
      assert.ok(ask > 0 && ask < row.indexOf('register a new name'), `${skill.name}: ${row}`)
    }
  }
})

test('D-19: no skill suggests a wider key mode or a root user', async () => {
  const weakens = (s) => WEAKENING.some((pattern) => pattern.test(s))
  for (const bad of ['chmod 644 my-service.key', 'chmod -R 0755 state/creds', 'chmod go+r my-service.key', 'user: "0:0"', 'user: root', 'docker compose run --user root admin', 'sudo cat my-service.key']) {
    assert.ok(weakens(bad), bad)
  }
  for (const good of ['chmod 600 <key-file>', 'sudo -u gaia gaia status', 'a broader `chmod`, an access-control entry']) {
    assert.ok(!weakens(good), good)
  }
  for (const skill of list.SKILLS) {
    const text = await committed(skill)
    for (const pattern of WEAKENING) assert.doesNotMatch(text, pattern, skill.name)
  }
})

// --- the doctor options the skills give (D-21) ---
// shipped-surfaces.test.mjs compares command words only and stops at the first
// option, so this is what ties an option in a skill to the generated reference.

const REPO = fileURLToPath(new URL('../../../', import.meta.url))

// The fenced blocks and the inline spans of a markdown file. A span may be
// wrapped over two lines, and a shell line may go on after a backslash.
function codeOf(markdown) {
  const blocks = []
  const prose = markdown.replace(/^[ \t]*(`{3,}|~{3,})[^\n]*\n([\s\S]*?)^[ \t]*\1[ \t]*$/gm, (_, _fence, body) => {
    blocks.push(body.replace(/\\\n/g, ' '))
    return '\n'
  })
  const spans = [...prose.matchAll(/`([^`]+)`/g)].map((match) => match[1].replace(/\s+/g, ' '))
  return { blocks, spans }
}

// Every option written after the doctor command, run as `gaia doctor` or
// through the admin container, whose entry point is gaia.
function doctorOptions({ blocks, spans }) {
  return [...blocks, ...spans].flatMap((code) =>
    [...code.matchAll(/\b(?:gaia|admin) doctor\b([^\n|;&#]*)/g)].flatMap((use) =>
      use[1].split(/\s+/).filter((word) => /^--?[A-Za-z]/.test(word)).map((word) => word.split('=')[0])
    )
  )
}

const flagsOf = (reference) =>
  new Set([...reference.matchAll(/^\| `--?[^|]*/gm)].flatMap((row) => row[0].match(/--?[A-Za-z][A-Za-z0-9-]*/g)))

test('every option a skill gives to the doctor is a flag of the generated reference', async () => {
  // The helpers find a misspelt option in a block, a continued line and a wrapped span.
  const fixture = '```sh\ndocker compose run --rm admin doctor \\\n  --jsn | jq\n```\nRun `gaia doctor\n--bundel <dir>`, not `--other`.\n'
  assert.deepEqual(doctorOptions(codeOf(fixture)), ['--jsn', '--bundel'])

  const flags = flagsOf(await readFile(path.join(REPO, 'apps/docs/content/reference/cli/doctor.md'), 'utf8'))
  for (const flag of ['--bundle', '--client', '--json']) assert.ok(flags.has(flag), `the flag table has no ${flag}`)

  const given = []
  for (const skill of list.SKILLS) {
    const source = list.sourceOf(skill)
    const code = codeOf(await readFile(path.join(REPO, source), 'utf8'))
    for (const option of doctorOptions(code)) {
      assert.ok(flags.has(option), `${source} gives ${option} to the doctor, which has no such flag`)
      given.push(option)
    }
  }
  assert.ok(given.includes('--bundle'), 'no skill names the bundle check, so the test above may read nothing')
})

// The releases that the blocks of a skill or a guide download do not have the
// option, so no block that a reader runs may hold it.
test('no fenced block of a skill or a guide holds --bundle', async () => {
  const files = [
    ...list.SKILLS.map(list.sourceOf),
    ...['go', 'nextjs', 'rust-actix'].map((name) => `apps/docs/content/integrations/${name}.md`)
  ]
  for (const file of files) {
    const { blocks } = codeOf(await readFile(path.join(REPO, file), 'utf8'))
    assert.ok(blocks.length > 0, `${file}: no block was read`)
    assert.ok(!blocks.some((block) => block.includes('--bundle')), `${file} has --bundle in a fenced block`)
  }
})

// --- versions on the skill pages (D-19, D-20) ---

const indexPage = () => readFile(path.join(appDir, 'content', 'skills', 'index.md'), 'utf8')
const skillPage = (skill) => readFile(path.join(appDir, 'content', 'skills', `${skill.name}.md`), 'utf8')
const indexCommands = async () => [...(await indexPage()).matchAll(/^```sh\n([\s\S]*?)\n```/gm)].map((m) => m[1])
const versionOf = async (skill) => (await headerOf(skill)).metadata.version

// The sentences every surface but llms.txt shows, from the header of the file.
async function sentencesOf(skill) {
  const { version, 'requires-base': base } = (await headerOf(skill)).metadata
  return base ? `Version ${version}. Needs ${BASE} ${base} or later.` : `Version ${version}.`
}

test('D-19: each skill page states the version of its skill file under the title and summary', async () => {
  for (const skill of list.SKILLS) {
    const page = await skillPage(skill)
    const paragraphs = page.slice(page.indexOf(`\n# ${skill.title}\n`) + 1).split('\n\n')
    assert.equal(paragraphs[2], await sentencesOf(skill), skill.name)
    assert.equal(page.match(/\bVersion \d+\.\d+\.\d+\./g).length, 1, `${skill.name}: one version sentence`)
    const { metadata } = await headerOf(skill)
    assert.equal(list.versionSentencesOf({ ...skill, version: metadata.version, requiresBase: metadata['requires-base'] }), paragraphs[2])
  }
})

test('D-19: each item of the skills index ends with the version of its skill file', async () => {
  const items = (await indexPage()).split('\n').filter((line) => line.startsWith('- [consuming-'))
  assert.equal(items.length, list.SKILLS.length)
  for (const [i, skill] of list.SKILLS.entries()) {
    assert.ok(items[i].endsWith(`. ${await sentencesOf(skill)}`), items[i])
  }
})

test('D-19, D-20: the index has the compare command of the list, after the install command', async () => {
  const index = await indexPage()
  assert.deepEqual([...index.matchAll(/^## (.+)$/gm)].map((m) => m[1]), ['Install all four', 'Check installed versions', 'The skills'])
  const command = (await indexCommands())[1]
  assert.equal(command, list.compareCommandOf(list.SKILLS, await defaultHost()))
  assert.ok(index.includes('Each address serves the latest version of its skill only.'))
  assert.ok(index.includes(`\`\`\`\n\n\`none\` means the copy predates versions. Run the install command again for each line where the two values differ.\n`))
})

// --- the compare command, as the page states it ---

const HEADER = (version) => `---\nname: x\nmetadata:\n  version: "${version}"\n---\n\nBody.\n`

// Every file under `dir` with its text, mode and time of change.
async function snapshot(dir) {
  const files = {}
  for (const entry of await readdir(dir, { recursive: true, withFileTypes: true })) {
    const file = path.join(entry.parentPath, entry.name)
    const { mode, mtimeMs } = await stat(file)
    files[path.relative(dir, file)] = { mode, mtimeMs, text: entry.isFile() ? await readFile(file, 'utf8') : null }
  }
  return files
}

const hasShell = (shell) => {
  try {
    execFileSync('sh', ['-c', `command -v ${shell}`], { stdio: 'ignore' })
    return true
  } catch {
    return false
  }
}

test('D-19: the compare command reports each installed copy, fails on a lost download and changes no file', async (t) => {
  const command = (await indexCommands())[1]
  assert.ok(command, 'the skills index has no compare command')
  const host = await defaultHost()
  const [base, go, rust, next] = list.SKILLS
  const current = await Promise.all(list.SKILLS.map(versionOf))

  const root = await mkdtemp(path.join(tmpdir(), 'gaia-compare-'))
  t.after(() => rm(root, { recursive: true, force: true }))
  const project = path.join(root, 'project')
  const home = path.join(root, 'home')
  await mkdir(home, { recursive: true })
  const install = async (skill, text) => {
    const file = path.join(project, list.sourceOf(skill))
    await mkdir(path.dirname(file), { recursive: true })
    await writeFile(file, text, 'utf8')
  }
  await install(base, await committed(base))
  // No version in the header: one that is not x.y.z, and one in the body.
  await install(go, `---\nname: x\nmetadata:\n  version: "$(touch marker)"\n---\n\n  version: "9.9.9"\n`)
  // Rust is not installed. The last copy is older and has Windows line ends.
  await install(next, HEADER('0.9.0').replaceAll('\n', '\r\n'))

  let served
  const server = createServer((req, res) => {
    const body = served.get(req.url)
    res.writeHead(body === undefined ? 404 : 200, { 'content-type': 'text/markdown' })
    res.end(body ?? 'no such page\n')
  })
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
  t.after(() => new Promise((resolve) => server.close(resolve)))
  const local = command.replaceAll(host, `http://127.0.0.1:${server.address().port}`)
  assert.ok(!local.includes(host))

  const whole = new Map()
  for (const skill of list.SKILLS) whole.set(list.rawUrlOf(skill), await committed(skill))
  // One download fails, one copy holds text to run and one is no skill at all.
  const broken = new Map(whole)
  broken.delete(list.rawUrlOf(go))
  broken.set(list.rawUrlOf(rust), HEADER('$(touch marker)'))
  broken.set(list.rawUrlOf(next), '<!doctype html>\n<p>version: "1.0.0"</p>\n')

  const installed = ['1.0.0', 'none', 'missing', '0.9.0']
  installed[0] = current[0]
  const lines = (published) => list.SKILLS.map((skill, i) => `${skill.name} installed=${installed[i]} published=${published[i]}\n`).join('')

  for (const [shell, flags] of [['sh', []], ['bash', ['--norc']], ['zsh', ['-f']]]) {
    await t.test(shell, { skip: hasShell(shell) ? false : `${shell} is not installed` }, async () => {
      const run = () =>
        promisify(execFile)(shell, [...flags, '-c', local], { cwd: project, env: { PATH: process.env.PATH, HOME: home }, timeout: 30_000 }).then(
          ({ stdout }) => ({ code: 0, stdout }),
          (err) => ({ code: err.code, stdout: err.stdout })
        )
      const before = await snapshot(project)

      served = whole
      assert.deepEqual(await run(), { code: 0, stdout: lines(current) })

      served = broken
      const { code, stdout } = await run()
      assert.equal(stdout, lines([current[0], 'unknown', 'unknown', 'unknown']))
      assert.equal(code, 1)

      assert.deepEqual(await snapshot(project), before)
    })
  }
})

// --- a skill does not look after its own updates (D-19) ---

// Whether a skill downloads a published skill or compares versions.
function checksItself(text) {
  const joined = text.replace(/\\\n\s*/g, ' ')
  return /\b(?:curl|wget)\b[^\n]*\/skills\/\S*skill\.md/.test(joined) || /\b(?:installed|published)=/.test(joined)
}

test('D-19: no skill fetches a published skill or compares versions in its own steps', async () => {
  for (const bad of [
    'curl -fsSL https://docs.example.test/skills/consuming-gaia-secrets/skill.md -o SKILL.md',
    'curl -fsSL \\\n  -o .claude/x https://docs.example.test/skills/$name/skill.md',
    'wget https://docs.example.test/skills/consuming-gaia-secrets-go/skill.md',
    'echo "$name installed=$installed"',
    'published=$(version < copy)'
  ]) {
    assert.ok(checksItself(bad), bad)
  }
  assert.ok(!checksItself('See https://stain-win.github.io/skills/consuming-gaia-secrets and the installed version of the client.'))
  for (const skill of list.SKILLS) assert.ok(!checksItself(await committed(skill)), skill.name)
})

// --- the changelog of each skill page (D-20) ---

const FIRST_ENTRY = 'First versioned release. An installed copy without a version line is older: run the install command again.'

// What is wrong with the changelog of a page of the skill at `version`.
function changelogProblems(page, version) {
  const sections = page.split('\n').filter((line) => line.startsWith('## '))
  if (sections.at(-1) !== '## Changelog') return ['the last section is not ## Changelog']
  const [lead, ...entries] = page.split('\n## Changelog\n')[1].split(/^### /m)
  const problems = lead.trim() === '' ? [] : ['text before the first version heading']
  if (entries.length === 0) return [...problems, 'no entry']
  const parsed = entries.map((entry) => {
    const [heading, ...body] = entry.split('\n')
    return { heading, body: body.join('\n').trim() }
  })
  if (parsed[0].heading !== version) problems.push(`the newest entry is ${parsed[0].heading}, the skill is ${version}`)
  for (const [i, { heading, body }] of parsed.entries()) {
    if (!/^\d+\.\d+\.\d+$/.test(heading)) problems.push(`${heading} is not a version`)
    if (i > 0 && !newer(parsed[i - 1].heading, heading)) problems.push(`${heading} is not older than the entry above it`)
    if (body === '') problems.push(`${heading} is empty`)
    // The first release is 1.0.0 and broke nothing; every later x.0.0 did.
    if (i < parsed.length - 1 && /^\d+\.0\.0$/.test(heading)) {
      for (const start of ['What broke:', 'What to do:']) {
        if (!body.split('\n').some((line) => line.startsWith(start))) problems.push(`${heading} has no ${start} line`)
      }
    }
  }
  const oldest = parsed.at(-1)
  if (oldest.heading !== '1.0.0' || oldest.body !== FIRST_ENTRY) problems.push('the oldest entry is not the first release')
  return problems
}

test('D-20: the changelog rules accept one entry or many and name each fault', () => {
  const page = (...entries) => `# x\n\n## Install\n\n## Changelog\n\n${entries.join('\n\n')}\n`
  const first = `### 1.0.0\n\n${FIRST_ENTRY}`
  const major = '### 2.0.0\n\nWhat broke: the flag.\n\nWhat to do: rename it.'
  assert.deepEqual(changelogProblems(page(first), '1.0.0'), [])
  assert.deepEqual(changelogProblems(page('### 2.10.0\n\nb', '### 2.9.0\n\na', major, first), '2.10.0'), [])
  for (const [bad, version] of [
    [page(), '1.0.0'],
    [page(first), '1.0.1'],
    [page(first, '### 1.0.1\n\nlater'), '1.0.0'],
    [page('### 1.1.0', first), '1.1.0'],
    [page(first, first), '1.0.0'],
    [page('### 2.0.0\n\nWhat broke: the flag.', first), '2.0.0'],
    [page('### 2.0.0\n\nWhat to do: rename it.', first), '2.0.0'],
    [page('### 1.0.1\n\nonly a patch'), '1.0.1'],
    [`${page(first)}\n## Later\n`, '1.0.0']
  ]) {
    assert.notDeepEqual(changelogProblems(bad, version), [], bad)
  }
})

test('D-20: every skill page ends with its changelog, newest first', async () => {
  for (const skill of list.SKILLS) {
    assert.deepEqual(changelogProblems(await skillPage(skill), await versionOf(skill)), [], skill.name)
  }
})

// --- what scripts/verify-site.mjs holds the served index to ---

test('verify-site passes the served compare command only when it is the one the list yields', async (t) => {
  const host = 'https://docs.example.test'
  const install = list.installAllCommandOf(list.SKILLS, host)
  const compare = (await indexCommands())[1]?.replaceAll(await defaultHost(), host)
  assert.ok(compare, 'the skills index has no compare command')
  const fence = (...blocks) => `# Agent skills\n\n${blocks.map((block) => `\`\`\`sh\n${block}\n\`\`\``).join('\n\n')}\n`
  let index
  const server = createServer((req, res) => {
    res.writeHead(req.url === '/skills.md' ? 200 : 404, { 'content-type': 'text/markdown; charset=utf-8' })
    res.end(req.url === '/skills.md' ? index : 'no such page\n')
  })
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
  t.after(() => new Promise((resolve) => server.close(resolve)))
  const verdict = async (text) => {
    index = text
    const out = await promisify(execFile)(
      process.execPath,
      [path.join(appDir, 'scripts', 'verify-site.mjs'), `http://127.0.0.1:${server.address().port}`],
      { env: { ...process.env, DOCS_HOST: host }, timeout: 60_000 }
    ).then((run) => run.stdout, (err) => err.stdout)
    return out.split('\n').find((line) => line.includes('compares installed versions'))
  }
  assert.match((await verdict(fence(install, compare))) ?? 'no such check', /^PASS /)
  for (const bad of [fence(install), fence(install, `${compare} && true`), fence(install, compare, 'true')]) {
    assert.match((await verdict(bad)) ?? 'no such check', /^FAIL /, bad)
  }
})
