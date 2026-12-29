// listPages returns pages in navigation order: the order of the sidebar and of
// llms.txt. `_meta.js` key order wins inside a folder; the rest is URL byte order.
import assert from 'node:assert/strict'
import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import { listPages } from '../scripts/lib/pages.mjs'

const page = (title) => `---\ntitle: ${title}\ndescription: ${title} page.\n---\n\n# ${title}\n`

async function tree(t, files) {
  const dir = await mkdtemp(path.join(os.tmpdir(), 'gaia-docs-order-'))
  t.after(() => rm(dir, { recursive: true, force: true }))
  for (const [rel, text] of Object.entries(files)) {
    const file = path.join(dir, 'content', rel)
    await mkdir(path.dirname(file), { recursive: true })
    await writeFile(file, text, 'utf8')
  }
  return dir
}

const urls = async (dir) => (await listPages(dir)).map((p) => p.url)

test('without any _meta.js the order is the index first, then URL byte order, depth first', async (t) => {
  const dir = await tree(t, {
    'index.md': page('Home'),
    'zeta.md': page('Zeta'),
    'alpha/index.md': page('Alpha'),
    'alpha/b.md': page('B'),
    'alpha/a.md': page('A')
  })
  assert.deepEqual(await urls(dir), ['/', '/alpha', '/alpha/a', '/alpha/b', '/zeta'])
})

test('_meta.js key order decides the order inside its folder, at every level', async (t) => {
  const dir = await tree(t, {
    'index.md': page('Home'),
    '_meta.js': "export default { index: 'Overview', troubleshooting: 'T', reference: 'R' }\n",
    'reference/_meta.js': "export default { index: 'Overview', cli: 'CLI', grpc: 'gRPC', config: 'Configuration' }\n",
    'reference/index.md': page('Reference'),
    'reference/cli/index.md': page('CLI'),
    'reference/cli/x.md': page('X'),
    'reference/config.md': page('Config'),
    'reference/grpc/index.md': page('gRPC'),
    'troubleshooting/index.md': page('Troubleshooting')
  })
  assert.deepEqual(await urls(dir), [
    '/',
    '/troubleshooting',
    '/reference',
    '/reference/cli',
    '/reference/cli/x',
    '/reference/grpc',
    '/reference/config'
  ])
})

test('entries a _meta.js does not name follow the named ones, by URL byte order', async (t) => {
  const dir = await tree(t, {
    'index.md': page('Home'),
    '_meta.js': "export default { second: 'Second' }\n",
    'second.md': page('Second'),
    'b.md': page('B'),
    'a.md': page('A')
  })
  assert.deepEqual(await urls(dir), ['/', '/second', '/a', '/b'])
})

test('a _meta.js whose default export is not an object is rejected', async (t) => {
  const dir = await tree(t, {
    'index.md': page('Home'),
    '_meta.js': 'export default 42\n'
  })
  await assert.rejects(listPages(dir), /default export must be an object/)
})

test('the site lists Operations after Skills and before Reference', async () => {
  const site = await listPages(fileURLToPath(new URL('..', import.meta.url)))
  const sections = [...new Set(site.map((p) => p.url.split('/')[1]))]
  const operations = sections.indexOf('operations')
  assert.ok(operations > 0, 'the site has an Operations section')
  assert.deepEqual(sections.slice(operations - 1, operations + 2), ['skills', 'operations', 'reference'])
})

test('docsHost accepts only a bare origin', async () => {
  const { docsHost } = await import('../scripts/lib/pages.mjs')
  const saved = process.env.DOCS_HOST
  try {
    for (const good of ['https://docs.example.test', 'https://docs.example.test:8443', 'http://127.0.0.1:8080', 'https://docs.example.test/']) {
      process.env.DOCS_HOST = good
      assert.equal(docsHost(process.cwd()), good.replace(/\/$/, ''))
    }
    for (const bad of [
      'https://docs.gaia.dev@evil.example',
      'https://x)[a](https:',
      'https://docs.example.test?x=1',
      'https://docs.example.test#f',
      'https://docs.example.test/path',
      'https://-bad.example',
      'ftp://docs.example.test',
      'https://docs.example.test:999999',
    ]) {
      process.env.DOCS_HOST = bad
      assert.throws(() => docsHost(process.cwd()), undefined, bad)
    }
  } finally {
    if (saved === undefined) delete process.env.DOCS_HOST
    else process.env.DOCS_HOST = saved
  }
})
