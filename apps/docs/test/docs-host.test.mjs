// One docs-host value in every build output (D-22). The default host is the
// literal the rewrite replaces; it is written here as a variable so the
// fixtures read as "default host" and "build host", not as site content.
import assert from 'node:assert/strict'
import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { buildAgentSurface } from '../scripts/build-agent-surface.mjs'
import { remarkDocsHost, rewriteDefaultHost } from '../scripts/lib/docs-host-rewrite.mjs'
import { imageLinesOf, SKILLS, sourceOf } from '../scripts/lib/skills.mjs'

const FROM = 'https://stain-win.github.io'
const TO = 'http://127.0.0.1:8080'
const rewrite = (text) => rewriteDefaultHost(text, { from: FROM, to: TO })

test('rewriteDefaultHost replaces the origin before a slash, the end, whitespace, a parenthesis or a quote', () => {
  assert.equal(rewrite(`${FROM}/concepts`), `${TO}/concepts`)
  assert.equal(rewrite(FROM), TO)
  assert.equal(rewrite(`see ${FROM} now`), `see ${TO} now`)
  assert.equal(rewrite(`[a](${FROM}/x)`), `[a](${TO}/x)`)
  assert.equal(rewrite(`href="${FROM}/x" src='${FROM}/y'`), `href="${TO}/x" src='${TO}/y'`)
  assert.equal(rewrite(`a ${FROM}/one and ${FROM}/two\n${FROM}\n`), `a ${TO}/one and ${TO}/two\n${TO}\n`)
})

test('rewriteDefaultHost leaves a host that only starts with the default host untouched', () => {
  for (const lookalike of [
    `${FROM}x/path`,
    `${FROM}.evil.test/path`,
    `${FROM}@evil.test/path`,
    `${FROM}:8443/path`,
    `${FROM}-evil.test`,
    'https://other.example/path'
  ]) {
    assert.equal(rewrite(lookalike), lookalike)
  }
})

test('rewriteDefaultHost is the identity when the hosts match', () => {
  const text = `curl -fsSL ${FROM}/skills/x -o y\n${FROM}\n`
  assert.equal(rewriteDefaultHost(text, { from: FROM, to: FROM }), text)
})

test('rewriteDefaultHost treats the origin as text, not as a pattern', () => {
  const from = 'https://stain-win.github.io'
  assert.equal(rewriteDefaultHost('https://stain-winXgithubYio/a', { from, to: TO }), 'https://stain-winXgithubYio/a')
  assert.equal(rewriteDefaultHost(`${from}/a`, { from, to: 'https://$&.test' }), 'https://$&.test/a')
})

test('remarkDocsHost rewrites links, definitions, code, inline code and text in a tree', () => {
  const tree = {
    type: 'root',
    children: [
      {
        type: 'paragraph',
        children: [
          { type: 'text', value: `Open ${FROM}/quickstart first.` },
          { type: 'link', url: `${FROM}/concepts`, children: [{ type: 'text', value: 'Concepts' }] },
          { type: 'inlineCode', value: `${FROM}/skills` },
          { type: 'link', url: `${FROM}x/other`, children: [] }
        ]
      },
      { type: 'definition', identifier: 'd', url: `${FROM}/deployment` },
      { type: 'code', lang: 'sh', value: `curl -fsSL ${FROM}/skills/consuming-gaia-secrets/skill.md` }
    ]
  }
  remarkDocsHost({ from: FROM, to: TO })(tree)
  const [para, definition, code] = tree.children
  assert.equal(para.children[0].value, `Open ${TO}/quickstart first.`)
  assert.equal(para.children[1].url, `${TO}/concepts`)
  assert.equal(para.children[2].value, `${TO}/skills`)
  assert.equal(para.children[3].url, `${FROM}x/other`)
  assert.equal(definition.url, `${TO}/deployment`)
  assert.equal(code.value, `curl -fsSL ${TO}/skills/consuming-gaia-secrets/skill.md`)
})

test('remarkDocsHost also rewrites the source text nextra embeds in the page (sourceCode)', () => {
  const file = { value: `# T\n\ncurl ${FROM}/skills/x\n` }
  remarkDocsHost({ from: FROM, to: TO })({ type: 'root', children: [] }, file)
  assert.equal(file.value, `# T\n\ncurl ${TO}/skills/x\n`)
})

// A docs tree with one page that names the default host in a link and in a
// code block, the skill file, and the built HTML buildAgentSurface checks for.
async function fixture(t) {
  const root = await mkdtemp(path.join(tmpdir(), 'gaia-docs-host-'))
  t.after(() => rm(root, { recursive: true, force: true }))
  const docsDir = path.join(root, 'docs')
  const outDir = path.join(root, 'out')
  await mkdir(path.join(docsDir, 'content', 'skills'), { recursive: true })
  await mkdir(path.join(docsDir, 'generated'), { recursive: true })
  await mkdir(outDir, { recursive: true })
  await writeFile(path.join(docsDir, 'generated', 'site.json'), JSON.stringify({ defaultDocsHost: FROM }), 'utf8')
  const page = [
    '---',
    'title: "Install"',
    'description: "How to install the skill."',
    '---',
    '# Install',
    '',
    `Read ${FROM}/concepts and [the guide](${FROM}/deployment).`,
    '',
    '```sh',
    `curl -fsSL ${FROM}/skills/consuming-gaia-secrets/skill.md -o SKILL.md`,
    '```',
    ''
  ].join('\n')
  await writeFile(path.join(docsDir, 'content', 'skills', 'install.md'), page, 'utf8')
  await mkdir(path.join(outDir, 'skills'), { recursive: true })
  await writeFile(path.join(outDir, 'skills', 'install.html'), '<html></html>', 'utf8')
  const skill = `---\nname: consuming-gaia-secrets\nmetadata:\n  version: "1.0.0"\n---\nFollow ${FROM}/deployment/systemd, then ${FROM}/concepts.\n`
  for (const listed of SKILLS) {
    const file = path.join(root, sourceOf(listed))
    await mkdir(path.dirname(file), { recursive: true })
    await writeFile(file, skill, 'utf8')
  }
  const skillFile = path.join(root, '.claude', 'skills', 'consuming-gaia-secrets', 'SKILL.md')
  return { root, docsDir, outDir, skillFile, skill }
}

const buildFor = (fx, host) =>
  buildAgentSurface({ docsDir: fx.docsDir, outDir: fx.outDir, skillsRoot: fx.root, host, version: 'v1', commit: 'abc1234' })

const RAW = 'skills/consuming-gaia-secrets/skill.md'

test('buildAgentSurface for another host leaves no default-host origin in the md siblings, llms-full.txt or the raw skill', async (t) => {
  const fx = await fixture(t)
  await buildFor(fx, TO)
  const sibling = await readFile(path.join(fx.outDir, 'skills', 'install.md'), 'utf8')
  const full = await readFile(path.join(fx.outDir, 'llms-full.txt'), 'utf8')
  const raw = await readFile(path.join(fx.outDir, RAW), 'utf8')
  for (const [name, text] of [['sibling', sibling], ['llms-full.txt', full], ['raw skill', raw]]) {
    assert.ok(!text.includes(FROM), `${name} still names the default host`)
  }
  assert.ok(sibling.includes(`curl -fsSL ${TO}/skills/consuming-gaia-secrets/skill.md`))
  assert.ok(sibling.includes(`[the guide](${TO}/deployment`))
  assert.ok(full.includes(`${TO}/concepts`))
  assert.equal(raw, fx.skill.replaceAll(FROM, TO))
  assert.ok(raw.startsWith('---\n'))
})

test('buildAgentSurface for the default host writes the raw skill byte for byte', async (t) => {
  const fx = await fixture(t)
  await buildFor(fx, FROM)
  const raw = await readFile(path.join(fx.outDir, RAW))
  assert.deepEqual(raw, await readFile(fx.skillFile))
  const sibling = await readFile(path.join(fx.outDir, 'skills', 'install.md'), 'utf8')
  assert.ok(sibling.includes(`curl -fsSL ${FROM}/skills/consuming-gaia-secrets/skill.md`))
})

// Why the docs image would hold something from .claude/ other than the listed
// skills (T-04-45), or miss one of them. Empty when it would not.
function imageProblems(dockerfile, ignore, skills) {
  const want = imageLinesOf(skills)
  const problems = []
  const lines = (text) => text.split('\n').map((line) => line.trim()).filter((line) => !line.startsWith('#'))
  const same = (got, wanted, what) => {
    if (got.join('\n') !== wanted.join('\n')) problems.push(`${what}: ${JSON.stringify(got)}, want ${JSON.stringify(wanted)}`)
  }
  // What the ignore file lets into the build context.
  same(lines(ignore).filter((line) => line.startsWith('!')), ['!apps/docs', ...want.dockerignore], 'allowed paths')
  // What the Dockerfile reads from that context outside apps/docs, and every line naming .claude.
  const reads = lines(dockerfile).filter(
    (line) => /^(COPY|ADD)\s/i.test(line) && !line.includes('--from=') && !line.startsWith('COPY apps/docs/')
  )
  same(reads, want.dockerfile, 'copied paths')
  same(lines(dockerfile).filter((line) => line.includes('.claude')), want.dockerfile, 'lines naming .claude')
  return problems
}

const imageFiles = async () => {
  const dir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..', '..', 'deploy', 'docker')
  return {
    dockerfile: await readFile(path.join(dir, 'Dockerfile.docs'), 'utf8'),
    ignore: await readFile(path.join(dir, 'Dockerfile.docs.dockerignore'), 'utf8')
  }
}

test('the docs image adds exactly the listed skill files and nothing else from .claude/ (T-03-47)', async () => {
  const { dockerfile, ignore } = await imageFiles()
  assert.ok(SKILLS.length > 0)
  assert.deepEqual(imageProblems(dockerfile, ignore, SKILLS), [])
})

test('the image check rejects one more path under .claude/, a broad copy and a missing skill line', async () => {
  const { dockerfile, ignore } = await imageFiles()
  for (const extra of ['COPY .claude/settings.local.json /src/.claude/', 'COPY .claude/ /src/.claude/', 'ADD . /src', 'COPY . .']) {
    assert.notDeepEqual(imageProblems(`${dockerfile}${extra}\n`, ignore, SKILLS), [], extra)
  }
  for (const extra of ['!.claude/settings.local.json', '!.claude', '!.claude/**', '!**']) {
    assert.notDeepEqual(imageProblems(dockerfile, `${ignore}${extra}\n`, SKILLS), [], extra)
  }
  const missing = [...SKILLS, { name: 'consuming-gaia-secrets-zz' }]
  assert.equal(imageProblems(dockerfile, ignore, missing).length, 3)
})
