// The agent skill is part of the docs site (D-21): a raw file at a stable URL
// held by the manifest, listed in llms.txt, with a page that installs it.
import assert from 'node:assert/strict'
import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'
// Namespace imports: a symbol that does not exist yet fails inside the test
// that uses it, never as a load error for the whole file.
import * as surface from '../scripts/build-agent-surface.mjs'
import * as urls from '../scripts/check-urls.mjs'

const HOST = 'https://docs.example.test'
const VERSION = 'v1.2.3'
const COMMIT = '0123456789abcdef'
const SKILL = `---\nname: consuming-gaia-secrets\ndescription: Fixture skill.\n---\n\n# Consuming Gaia Secrets\n\nBody with a trailing space \nand no final newline`

const front = (title) => `---\ntitle: ${JSON.stringify(title)}\ndescription: ${JSON.stringify(`About ${title}`)}\n---\n\nBody.\n`

const CONTENT = {
  'index.mdx': front('Home'),
  'skills/index.md': front('Agent skills'),
  'skills/consuming-gaia-secrets.md': front('consuming-gaia-secrets')
}

// A docs tree, the HTML the site would build for it, and a fixture skill file.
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
  const skillFile = path.join(root, 'skill', 'SKILL.md')
  await mkdir(path.dirname(skillFile), { recursive: true })
  await writeFile(skillFile, SKILL, 'utf8')
  if (manifest !== undefined) await writeFile(path.join(docsDir, 'urls.manifest'), `# header\n${manifest.join('\n')}\n`, 'utf8')
  await writeFile(path.join(docsDir, 'redirects.txt'), '', 'utf8')
  await writeFile(path.join(docsDir, 'reserved-prefixes.txt'), reserved, 'utf8')
  return { root, docsDir, outDir, skillFile }
}

const build = (fx, extra = {}) =>
  surface.buildAgentSurface({ docsDir: fx.docsDir, outDir: fx.outDir, skillFile: fx.skillFile, host: HOST, version: VERSION, commit: COMMIT, ...extra })

const PAGES = ['/', '/skills', '/skills/consuming-gaia-secrets']

test('the raw skill URL is a single lowercase manifest-shaped path', () => {
  assert.deepEqual(urls.RAW_URLS, ['/skills/consuming-gaia-secrets/skill.md'])
})

test('D-21: the build writes the skill file byte-identical to its raw URL path, frontmatter first', async (t) => {
  const fx = await fixture(t)
  await build(fx)
  const written = await readFile(path.join(fx.outDir, urls.RAW_URLS[0].slice(1)))
  assert.equal(Buffer.compare(written, Buffer.from(SKILL, 'utf8')), 0)
  assert.equal(written.toString('utf8').split('\n')[0], '---')
})

test('D-21: llms.txt has exactly one line for the raw skill, under the Skills section', async (t) => {
  const fx = await fixture(t)
  await build(fx)
  const index = await readFile(path.join(fx.outDir, 'llms.txt'), 'utf8')
  const lines = index.split('\n').filter((l) => l.includes(`${HOST}${urls.RAW_URLS[0]}`))
  assert.equal(lines.length, 1, lines.join('\n'))
  assert.match(lines[0], /^- \[[^\]]+\]\(.+\): Agent skill: install into \.claude\/skills\/consuming-gaia-secrets\/SKILL\.md$/)
  const section = index.split('\n## ').find((s) => s.startsWith('Skills\n'))
  assert.ok(section?.includes(`${HOST}${urls.RAW_URLS[0]}`), 'the line sits in the Skills section')
})

test('D-21: a missing skill file fails the build instead of shipping a site without it', async (t) => {
  const fx = await fixture(t)
  await assert.rejects(build(fx, { skillFile: path.join(fx.root, 'nope', 'SKILL.md') }), /SKILL\.md|skill/i)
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
  for (const word of ['quickstart', 'concepts', 'Docker Compose, systemd and Ansible', 'consuming-gaia-secrets agent skill']) {
    assert.ok(surface.SUMMARY.includes(word), `${word}: ${surface.SUMMARY}`)
  }
  assert.ok(surface.SUMMARY.endsWith('and troubleshooting for gaia doctor checks.'), surface.SUMMARY)
})

// --- the committed skill and its page (D-21, D-22) ---

const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const SKILL_FILE = path.resolve(appDir, '..', '..', '.claude', 'skills', 'consuming-gaia-secrets', 'SKILL.md')
const INSTALL_TARGET = '.claude/skills/consuming-gaia-secrets/SKILL.md'

const defaultHost = async () => JSON.parse(await readFile(path.join(appDir, 'generated', 'site.json'), 'utf8')).defaultDocsHost
const manifestUrls = async () => new Set(urls.parseManifest(await readFile(path.join(appDir, 'urls.manifest'), 'utf8')).urls.map((u) => u.url))

test('D-22: the committed skill has the frontmatter Claude Code reads', async () => {
  const text = await readFile(SKILL_FILE, 'utf8')
  assert.equal(text.split('\n')[0], '---')
  const header = text.split('\n---\n', 1)[0]
  assert.match(header, /^name: consuming-gaia-secrets$/m)
  assert.match(header, /^description: \S/m)
})

test('D-22: every absolute URL in the skill is on the default docs host and maps to a manifest URL', async () => {
  const host = await defaultHost()
  const manifest = await manifestUrls()
  const text = await readFile(SKILL_FILE, 'utf8')
  // A URL ends at whitespace, a closing bracket or quote; sentence punctuation after it is not part of it.
  const found = [...text.matchAll(/https?:\/\/[^\s)`'"<>]+/g)].map((m) => m[0].replace(/[.,;:]+$/, ''))
  assert.ok(found.length > 0, 'the skill links the docs')
  for (const url of found) {
    assert.ok(url.startsWith(`${host}/`), `${url} is not on the default docs host ${host}`)
    const target = url.slice(host.length).replace(/\.md$/, '')
    assert.ok(manifest.has(target), `${url} maps to ${target}, which is not in urls.manifest`)
  }
})

test('D-21: the skills page installs the skill to exactly the path Claude Code reads, from the raw URL', async () => {
  const host = await defaultHost()
  const page = await readFile(path.join(appDir, 'content', 'skills', 'consuming-gaia-secrets.md'), 'utf8')
  const commands = [...page.matchAll(/^```sh\n([\s\S]*?)\n```/gm)].map((m) => m[1])
  assert.equal(commands.length, 1, 'one install command')
  assert.equal(
    commands[0],
    `mkdir -p .claude/skills/consuming-gaia-secrets && curl -fsSL ${host}${urls.RAW_URLS[0]} -o ${INSTALL_TARGET}`
  )
  assert.equal(commands[0].split('\n').length, 1, 'a one-line install')
})

test('D-23: the skills URLs are published and /skills is no longer reserved', async () => {
  const manifest = await manifestUrls()
  for (const url of ['/skills', '/skills/consuming-gaia-secrets', ...urls.RAW_URLS]) {
    assert.ok(manifest.has(url), `${url} is in urls.manifest`)
  }
  const reserved = await readFile(path.join(appDir, 'reserved-prefixes.txt'), 'utf8')
  assert.ok(!reserved.split('\n').includes('/skills'))
})
