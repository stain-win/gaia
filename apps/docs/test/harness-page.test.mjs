// The harness overview page and the names that must not reach the site: not in a
// page, not in a raw skill, not in the text built for agents. A failure names
// the file, the line and the string, and nothing else.
import assert from 'node:assert/strict'
import { access, mkdir, mkdtemp, readdir, readFile, rm, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import remarkFrontmatter from 'remark-frontmatter'
import remarkGfm from 'remark-gfm'
import remarkParse from 'remark-parse'
import { unified } from 'unified'
import { buildAgentSurface } from '../scripts/build-agent-surface.mjs'
import { docsHost, listPages } from '../scripts/lib/pages.mjs'
import { SKILLS, sourceOf } from '../scripts/lib/skills.mjs'

const appDir = fileURLToPath(new URL('..', import.meta.url))
const repoRoot = path.resolve(appDir, '..', '..')

const NAMES = ['check.sh', 'postcheck.sh', 'PROMPT.md', 'CHECK PASS', 'HARNESS PASS', 'HARNESS FAIL']

const PAGE = 'content/contributing/core-value-harness.md'
const WARNING =
  '## Run it\n\n> [!WARNING]\n>\n> A run gives the agent full access as your user, including your files and Docker. Run it only where you accept that.\n\n'
const CLOSING = 'The script stops and says what to do when something it needs is missing. The last line reports the result.'

const hits = (file, text) =>
  text.split('\n').flatMap((line, i) => NAMES.filter((name) => line.includes(name)).map((name) => `${file}:${i + 1}: ${name}`))

const textOf = (file) => readFile(file, 'utf8')

async function harnessPage() {
  const text = await textOf(path.join(appDir, PAGE)).catch((err) => {
    if (err.code === 'ENOENT') return ''
    throw err
  })
  assert.notEqual(text, '', `${PAGE} is published`)
  return unified().use(remarkParse).use(remarkFrontmatter).use(remarkGfm).parse(text)
}

test('each of the names is found, with its file and line', () => {
  for (const name of NAMES) {
    assert.ok(hits('page.md', `first\nsecond ${name} here\n`).includes(`page.md:2: ${name}`), name)
  }
  assert.deepEqual(hits('page.md', 'A check passes and the harness runs.\n'), [])
})

test('no page and no raw skill holds one of the names', async () => {
  const pages = await listPages(appDir)
  const files = [...pages.map((p) => path.join(appDir, p.file)), ...SKILLS.map((s) => path.join(repoRoot, sourceOf(s)))]
  assert.ok(pages.length > 50 && SKILLS.length > 0, 'the pages and skills were listed')
  const found = []
  for (const file of files) found.push(...hits(path.relative(repoRoot, file), await textOf(file)))
  assert.deepEqual(found, [])
})

// CI runs the tests before the site is built, so the text for agents is built
// here from the sources, over empty stand-ins for the HTML pages. A site that
// is already built is read as well.
test('the text built for agents holds none of the names', async (t) => {
  const outDir = await mkdtemp(path.join(os.tmpdir(), 'gaia-docs-agent-'))
  t.after(() => rm(outDir, { recursive: true, force: true }))
  for (const page of await listPages(appDir)) {
    const html = path.join(outDir, `${page.url === '/' ? 'index' : page.url.slice(1)}.html`)
    await mkdir(path.dirname(html), { recursive: true })
    await writeFile(html, '', 'utf8')
  }
  await buildAgentSurface({ docsDir: appDir, outDir, host: docsHost(appDir), version: 'test', commit: 'unknown' })

  const built = (await readdir(outDir, { recursive: true })).filter((f) => /\.(md|txt)$/.test(f))
  for (const must of ['llms.txt', 'llms-full.txt']) assert.ok(built.includes(must), `${must} was built`)
  const found = []
  for (const file of built) found.push(...hits(file, await textOf(path.join(outDir, file))))
  for (const file of ['out/llms.txt', 'out/llms-full.txt']) {
    const full = path.join(appDir, file)
    if (await access(full).then(() => true, () => false)) found.push(...hits(file, await textOf(full)))
  }
  assert.deepEqual(found, [])
})

test('the harness page has its two sections, the warning and the closing sentence', async () => {
  const tree = await harnessPage()
  const headings = tree.children
    .filter((n) => n.type === 'heading' && n.depth > 1)
    .map((n) => `${n.depth} ${n.children.map((c) => c.value).join('')}`)
  assert.deepEqual(headings, ['2 What it is', '2 Run it'])
  const text = await textOf(path.join(appDir, PAGE))
  assert.ok(text.includes(WARNING), 'the warning opens "Run it"')
  assert.ok(text.endsWith(`\n\n${CLOSING}\n`), 'the closing sentence ends the page')
})

test('the harness page links to nothing in the harness folder', async () => {
  const links = []
  const walk = (node) => {
    if (node.type === 'link' || node.type === 'definition') links.push(node.url)
    for (const child of node.children ?? []) walk(child)
  }
  walk(await harnessPage())
  assert.deepEqual(links.filter((url) => /(^|\/)harness(\/|#|$)/.test(url)), [])
})
