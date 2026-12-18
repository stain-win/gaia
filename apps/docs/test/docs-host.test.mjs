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

const FROM = 'https://docs.gaia.dev'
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
  const from = 'https://docs.gaia.dev'
  assert.equal(rewriteDefaultHost('https://docsXgaiaYdev/a', { from, to: TO }), 'https://docsXgaiaYdev/a')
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
  const skillFile = path.join(root, 'skill', 'SKILL.md')
  await mkdir(path.dirname(skillFile), { recursive: true })
  const skill = `---\nname: consuming-gaia-secrets\n---\nFollow ${FROM}/deployment/systemd, then ${FROM}/concepts.\n`
  await writeFile(skillFile, skill, 'utf8')
  return { docsDir, outDir, skillFile, skill }
}

const buildFor = (fx, host) =>
  buildAgentSurface({ docsDir: fx.docsDir, outDir: fx.outDir, skillFile: fx.skillFile, host, version: 'v1', commit: 'abc1234' })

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

test('the docs image allow-list adds the skill file and nothing else to the build context (T-03-47)', async () => {
  const repo = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..', '..')
  const ignore = await readFile(path.join(repo, 'deploy', 'docker', 'Dockerfile.docs.dockerignore'), 'utf8')
  const allowed = ignore.split('\n').filter((line) => line.startsWith('!'))
  assert.deepEqual(allowed, ['!apps/docs', '!.claude/skills/consuming-gaia-secrets/SKILL.md'])
  const dockerfile = await readFile(path.join(repo, 'deploy', 'docker', 'Dockerfile.docs'), 'utf8')
  assert.match(dockerfile, /^COPY \.claude\/skills\/consuming-gaia-secrets\/SKILL\.md \/src\/\.claude\/skills\/consuming-gaia-secrets\/SKILL\.md$/m)
})
