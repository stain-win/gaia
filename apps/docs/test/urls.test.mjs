import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { RAW_URLS, checkUrls, parseManifest, parseRedirects, writeManifest } from '../scripts/check-urls.mjs'

const script = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../scripts/check-urls.mjs')

const front = (title) => `---\ntitle: ${JSON.stringify(title)}\ndescription: ${JSON.stringify(`About ${title}`)}\n---\n\nBody.\n`

// content-relative file -> the built HTML the site holds for it.
function htmlOf(rel) {
  const segments = rel.replace(/\.(md|mdx)$/, '').split('/')
  if (segments[segments.length - 1] === 'index') segments.pop()
  return (segments.length === 0 ? 'index' : segments.join('/')) + '.html'
}

const CONTENT = {
  'index.mdx': front('Home'),
  'reference/cli/index.md': front('CLI'),
  'reference/cli/start.md': front('start'),
  'reference/config.md': front('Config'),
  'troubleshooting/index.md': front('Troubleshooting'),
  'troubleshooting/daemon.reachable.md': front('daemon.reachable')
}
// The published raw files (RAW_URLS) are part of every clean manifest, and no reserved prefix covers them.
const CLEAN_MANIFEST = ['/', '/reference/cli', '/reference/cli/start', '/reference/config', '/troubleshooting', '/troubleshooting/daemon.reachable', ...RAW_URLS].sort()
const RESERVED = '# reserved\n/quickstart\n/concepts\n/deployment\n/integrations\n/mcp\n'

async function fixture(t, { content = CONTENT, manifest = CLEAN_MANIFEST, redirects = '', reserved = RESERVED } = {}) {
  const root = await mkdtemp(path.join(tmpdir(), 'gaia-urls-'))
  t.after(() => rm(root, { recursive: true, force: true }))
  const docsDir = path.join(root, 'docs')
  const outDir = path.join(docsDir, 'out')
  await mkdir(outDir, { recursive: true })
  for (const [rel, text] of Object.entries(content)) {
    const file = path.join(docsDir, 'content', rel)
    await mkdir(path.dirname(file), { recursive: true })
    await writeFile(file, text, 'utf8')
    const page = path.join(outDir, htmlOf(rel))
    await mkdir(path.dirname(page), { recursive: true })
    await writeFile(page, '<html></html>', 'utf8')
  }
  await writeFile(path.join(outDir, '404.html'), '<html></html>', 'utf8')
  if (manifest !== null) await writeFile(path.join(docsDir, 'urls.manifest'), `# header\n${manifest.join('\n')}\n`, 'utf8')
  if (redirects !== null) await writeFile(path.join(docsDir, 'redirects.txt'), redirects, 'utf8')
  if (reserved !== null) await writeFile(path.join(docsDir, 'reserved-prefixes.txt'), reserved, 'utf8')
  return { root, docsDir, outDir }
}

const only = (errors, needle) => errors.filter((e) => e.includes(needle))

test('a clean fixture passes', async (t) => {
  const { docsDir, outDir } = await fixture(t)
  assert.deepEqual(await checkUrls({ docsDir, outDir }), [])
})

test('rule 1: a manifest URL that is neither a built page nor a redirect source fails naming it', async (t) => {
  const { docsDir, outDir } = await fixture(t, { manifest: [...CLEAN_MANIFEST, '/reference/gone'].sort() })
  const errors = await checkUrls({ docsDir, outDir })
  assert.equal(errors.length, 1, errors.join('\n'))
  assert.match(errors[0], /^rule 1: \/reference\/gone /)
})

test('rule 1: a removed page covered by a redirect passes', async (t) => {
  const content = { ...CONTENT }
  delete content['reference/cli/start.md']
  const { docsDir, outDir } = await fixture(t, { content, redirects: '/reference/cli/start /reference/cli\n' })
  assert.deepEqual(await checkUrls({ docsDir, outDir }), [])
})

test('rule 2: a built page missing from the manifest fails naming it', async (t) => {
  const { docsDir, outDir } = await fixture(t, { manifest: CLEAN_MANIFEST.filter((u) => u !== '/reference/config') })
  const errors = await checkUrls({ docsDir, outDir })
  assert.equal(errors.length, 1, errors.join('\n'))
  assert.match(errors[0], /^rule 2: built page \/reference\/config /)
  assert.match(errors[0], /npm run urls:update/)
})

test('rule 3: a redirect target that is not a built page fails naming the line', async (t) => {
  const { docsDir, outDir } = await fixture(t, {
    manifest: [...CLEAN_MANIFEST, '/old'].sort(),
    redirects: '# header\n/old /reference/nowhere\n'
  })
  const errors = await checkUrls({ docsDir, outDir })
  assert.equal(errors.length, 1, errors.join('\n'))
  assert.match(errors[0], /^rule 3: redirects\.txt line 2: target \/reference\/nowhere is not a built page/)
})

test('rule 3: a chained redirect fails', async (t) => {
  const { docsDir, outDir } = await fixture(t, {
    manifest: [...CLEAN_MANIFEST, '/a', '/b'].sort(),
    redirects: '/a /b\n/b /reference/cli\n'
  })
  const errors = await checkUrls({ docsDir, outDir })
  assert.equal(only(errors, 'rule 3').length, 1, errors.join('\n'))
  assert.match(only(errors, 'rule 3')[0], /line 1: target \/b is itself a redirect source/)
})

test('rule 3: a redirect loop fails', async (t) => {
  const { docsDir, outDir } = await fixture(t, {
    manifest: [...CLEAN_MANIFEST, '/a', '/b'].sort(),
    redirects: '/a /b\n/b /a\n'
  })
  const errors = await checkUrls({ docsDir, outDir })
  assert.equal(only(errors, 'rule 3').length, 2, errors.join('\n'))
})

test('rule 4: a redirect source that is a live page fails naming the line', async (t) => {
  const { docsDir, outDir } = await fixture(t, { redirects: '/reference/config /reference/cli\n' })
  const errors = await checkUrls({ docsDir, outDir })
  assert.equal(errors.length, 1, errors.join('\n'))
  assert.match(errors[0], /^rule 4: redirects\.txt line 1: source \/reference\/config is a live page/)
})

test('reserved prefix: a page under /mcp fails naming the page and the prefix', async (t) => {
  const { docsDir, outDir } = await fixture(t, {
    content: { ...CONTENT, 'mcp/tools.md': front('Tools') },
    manifest: [...CLEAN_MANIFEST, '/mcp/tools'].sort()
  })
  const errors = await checkUrls({ docsDir, outDir })
  assert.equal(errors.length, 1, errors.join('\n'))
  assert.match(errors[0], /^reserved: page \/mcp\/tools .*reserved prefix \/mcp/)
})

test('reserved prefix: a prefix is matched on a segment boundary', async (t) => {
  const { docsDir, outDir } = await fixture(t, {
    content: { ...CONTENT, 'mcpx.md': front('Mcpx') },
    manifest: [...CLEAN_MANIFEST, '/mcpx'].sort()
  })
  assert.deepEqual(await checkUrls({ docsDir, outDir }), [])
})

test('a missing manifest or reserved-prefixes file fails', async (t) => {
  const a = await fixture(t, { manifest: null })
  assert.match((await checkUrls({ docsDir: a.docsDir, outDir: a.outDir }))[0], /^urls\.manifest: missing/)
  const b = await fixture(t, { reserved: null })
  assert.match((await checkUrls({ docsDir: b.docsDir, outDir: b.outDir }))[0], /^reserved-prefixes\.txt: missing/)
})

test('manifest format: unsorted, duplicate, malformed and mid-file comment lines fail with the line number', async (t) => {
  const { docsDir, outDir } = await fixture(t)
  await writeFile(
    path.join(docsDir, 'urls.manifest'),
    ['# h', '/', '/reference/config', '/reference/cli', '/reference/cli', '/Bad', '# late', ''].join('\n'),
    'utf8'
  )
  const errors = await checkUrls({ docsDir, outDir })
  assert.ok(only(errors, 'urls.manifest:4: /reference/cli is out of order').length === 1, errors.join('\n'))
  assert.ok(only(errors, 'urls.manifest:5: duplicate URL /reference/cli').length === 1, errors.join('\n'))
  assert.ok(only(errors, 'urls.manifest:6: "/Bad"').length === 1, errors.join('\n'))
  assert.ok(only(errors, 'urls.manifest:7: comment').length === 1, errors.join('\n'))
})

test('built tree: a page without built HTML and a stray built page fail', async (t) => {
  const { docsDir, outDir } = await fixture(t)
  await rm(path.join(outDir, 'reference', 'config.html'))
  await writeFile(path.join(outDir, 'stray.html'), '<html></html>', 'utf8')
  const errors = await checkUrls({ docsDir, outDir })
  assert.equal(only(errors, 'built: /reference/config').length, 1, errors.join('\n'))
  assert.equal(only(errors, 'built: stray.html').length, 1, errors.join('\n'))
})

test('a dotted slug maps to its .html file', async (t) => {
  const { docsDir, outDir } = await fixture(t)
  await rm(path.join(outDir, 'troubleshooting', 'daemon.reachable.html'))
  const errors = await checkUrls({ docsDir, outDir })
  assert.match(errors[0], /built: \/troubleshooting\/daemon\.reachable .*troubleshooting\/daemon\.reachable\.html/)
})

// --- --write ---

test('--write appends missing built pages in sorted position and never removes a line', async (t) => {
  const { docsDir, outDir } = await fixture(t, { manifest: ['/', '/reference/cli', '/reference/cli/gone', '/troubleshooting'] })
  const added = await writeManifest({ docsDir, outDir })
  assert.deepEqual(added, ['/reference/cli/start', '/reference/config', '/troubleshooting/daemon.reachable', ...RAW_URLS])
  const text = await readFile(path.join(docsDir, 'urls.manifest'), 'utf8')
  assert.equal(text.split('\n')[0], '# header')
  assert.deepEqual(
    text.split('\n').filter((l) => l.startsWith('/')),
    ['/', '/reference/cli', '/reference/cli/gone', '/reference/cli/start', '/reference/config', '/troubleshooting', '/troubleshooting/daemon.reachable', ...RAW_URLS].sort()
  )
  assert.deepEqual(await writeManifest({ docsDir, outDir }), [], 'idempotent')
})

test('--write seeds a manifest that does not exist, with a header', async (t) => {
  const { docsDir, outDir } = await fixture(t, { manifest: null })
  assert.equal((await writeManifest({ docsDir, outDir })).length, CLEAN_MANIFEST.length)
  const text = await readFile(path.join(docsDir, 'urls.manifest'), 'utf8')
  assert.match(text, /^# .*\n(# .*\n)*\//)
  assert.deepEqual(await checkUrls({ docsDir, outDir }), [])
})

test('--write refuses a reserved-prefix page, a missing build and a damaged manifest, writing nothing', async (t) => {
  const reservedFix = await fixture(t, { content: { ...CONTENT, 'mcp/tools.md': front('Tools') }, manifest: ['/'] })
  await assert.rejects(writeManifest(reservedFix), /reserved: page \/mcp\/tools/)
  assert.equal((await readFile(path.join(reservedFix.docsDir, 'urls.manifest'), 'utf8')).split('\n').filter((l) => l.startsWith('/')).length, 1)

  const unbuilt = await fixture(t)
  await rm(path.join(unbuilt.outDir, 'reference', 'config.html'))
  await assert.rejects(writeManifest(unbuilt), /built: \/reference\/config/)

  const damaged = await fixture(t)
  await writeFile(path.join(damaged.docsDir, 'urls.manifest'), '# h\n/b\n/a\n', 'utf8')
  await assert.rejects(writeManifest(damaged), /out of order/)
  assert.equal(await readFile(path.join(damaged.docsDir, 'urls.manifest'), 'utf8'), '# h\n/b\n/a\n')
})

// --- --base ---

function sh(cwd, ...args) {
  return execFileSync('git', ['-c', 'user.name=t', '-c', 'user.email=t@example.test', '-c', 'commit.gpgsign=false', ...args], { cwd, encoding: 'utf8' })
}

test('--base: a manifest line removed since the base ref fails naming the URL', async (t) => {
  const { root, docsDir, outDir } = await fixture(t)
  sh(root, 'init', '-q')
  sh(root, 'add', '.')
  sh(root, 'commit', '-q', '-m', 'base')
  // Remove a line (a redirect would otherwise cover it) from the working copy.
  const kept = CLEAN_MANIFEST.filter((u) => u !== '/reference/cli/start')
  await writeFile(path.join(docsDir, 'urls.manifest'), `# header\n${kept.join('\n')}\n`, 'utf8')
  await writeFile(path.join(docsDir, 'redirects.txt'), '/reference/cli/start /reference/cli\n', 'utf8')
  const errors = await checkUrls({ docsDir, outDir, base: 'HEAD' })
  assert.equal(only(errors, 'base: /reference/cli/start ').length, 1, errors.join('\n'))
})

test('--base: an unchanged or grown manifest passes', async (t) => {
  const { root, docsDir, outDir } = await fixture(t)
  sh(root, 'init', '-q')
  sh(root, 'add', '.')
  sh(root, 'commit', '-q', '-m', 'base')
  assert.deepEqual(await checkUrls({ docsDir, outDir, base: 'HEAD' }), [])
  await writeFile(path.join(docsDir, 'content', 'extra.md'), front('Extra'), 'utf8')
  await writeFile(path.join(outDir, 'extra.html'), '<html></html>', 'utf8')
  await writeFile(path.join(docsDir, 'urls.manifest'), `# header\n${[...CLEAN_MANIFEST, '/extra'].sort().join('\n')}\n`, 'utf8')
  assert.deepEqual(await checkUrls({ docsDir, outDir, base: 'HEAD' }), [])
})

test('--base: a base without the manifest passes with a notice', async (t) => {
  const { root, docsDir, outDir } = await fixture(t, { manifest: null })
  sh(root, 'init', '-q')
  sh(root, 'add', '.')
  sh(root, 'commit', '-q', '-m', 'base without manifest')
  await writeManifest({ docsDir, outDir })
  const notices = []
  const errors = await checkUrls({ docsDir, outDir, base: 'HEAD', onNotice: (m) => notices.push(m) })
  assert.deepEqual(errors, [])
  assert.equal(notices.length, 1)
  assert.match(notices[0], /urls\.manifest does not exist at HEAD/)
})

test('--base: a base ref that is not a commit, or looks like an option, throws', async (t) => {
  const { root, docsDir, outDir } = await fixture(t)
  sh(root, 'init', '-q')
  sh(root, 'add', '.')
  sh(root, 'commit', '-q', '-m', 'base')
  await assert.rejects(checkUrls({ docsDir, outDir, base: 'no-such-ref' }), /not a commit/)
  await assert.rejects(checkUrls({ docsDir, outDir, base: '--output=/tmp/x' }), /not a plain git ref/)
})

test('script usage: unknown flags exit 2', () => {
  const res = spawnSync(process.execPath, [script, '--nope'], { encoding: 'utf8' })
  assert.equal(res.status, 2)
  assert.match(res.stderr, /usage:/)
  const noRef = spawnSync(process.execPath, [script, '--base'], { encoding: 'utf8' })
  assert.equal(noRef.status, 2)
})

// --- parseManifest ---

test('parseManifest keeps the header and reports nothing for a clean file', () => {
  const parsed = parseManifest('# a\n# b\n/\n/x\n')
  assert.deepEqual(parsed.header, ['# a', '# b'])
  assert.deepEqual(parsed.urls.map((u) => u.url), ['/', '/x'])
  assert.deepEqual(parsed.errors, [])
})

// --- parseRedirects ---

test('parseRedirects: blank and # lines are ignored; a valid line becomes an entry', () => {
  const { entries, errors } = parseRedirects('# c\n\n   # indented comment\n/old /reference/cli\n/a.b\t/\n')
  assert.deepEqual(errors, [])
  assert.deepEqual(entries, [
    { line: 4, from: '/old', to: '/reference/cli' },
    { line: 5, from: '/a.b', to: '/' }
  ])
})

test('parseRedirects: CRLF line endings are accepted', () => {
  const { entries, errors } = parseRedirects('# c\r\n/old /reference/cli\r\n')
  assert.deepEqual(errors, [])
  assert.equal(entries.length, 1)
})

// Every hostile form is rejected, with the 1-based line number, and yields no entry.
const HOSTILE = [
  ['scheme', 'https://evil.example/x /reference/cli'],
  ['scheme in target', '/old https://evil.example/x'],
  ['protocol-relative source', '//evil /reference/cli'],
  ['protocol-relative target', '/old //evil.example'],
  ['dot-dot', '/a/../b /reference/cli'],
  ['dot-dot in target', '/old /a/../b'],
  ['dot segment', '/a/./b /reference/cli'],
  ['whitespace inside a path', '/a b /reference/cli'],
  ['placeholder', '/{path} /reference/cli'],
  ['placeholder in target', '/old /{http.request.uri}'],
  ['uppercase', '/A /reference/cli'],
  ['.md source', '/old.md /reference/cli'],
  ['.md target', '/old /reference/cli.md'],
  ['one field', '/old'],
  ['three fields', '/old /reference/cli /extra'],
  ['trailing comment field', '/old /reference/cli # note'],
  ['backslash', '/a\\b /reference/cli'],
  ['leading slash-backslash source', '/\\example.com /reference/cli'],
  ['leading slash-backslash target', '/old /\\example.com'],
  ['percent', '/a%2fb /reference/cli'],
  ['percent-encoded backslash', '/%5Cexample.com /reference/cli'],
  ['hash in source', '/a#b /reference/cli'],
  ['query in target', '/old /reference/cli?x=1'],
  ['double quote', '/a"b /reference/cli'],
  ['single quote', "/a'b /reference/cli"],
  ['backtick', '/a`b /reference/cli'],
  ['dollar', '/a$b /reference/cli'],
  ['brace', '/a{b /reference/cli'],
  ['wildcard', '/a* /reference/cli'],
  ['at sign', '/@m /reference/cli'],
  ['smuggled carriage return', '/old /reference/cli\r/evil /reference/cli'],
  ['smuggled carriage return before a comment', '/old /reference/cli\r# x'],
  ['stray carriage return', '/old\r /reference/cli'],
  ['non-breaking space separator', '/old /reference/cli'],
  ['line separator character', '/old /reference/cli /evil /reference/cli'],
  ['NUL byte', '/old\u0000 /reference/cli'],
  ['trailing slash source', '/old/ /reference/cli'],
  ['trailing slash target', '/old /reference/'],
  ['root source', '/ /reference/cli'],
  ['no leading slash', 'old /reference/cli'],
  ['dot first character', '/.hidden /reference/cli'],
  ['leading hyphen path', '/-x /reference/cli']
]

for (const [name, line] of HOSTILE) {
  test(`parseRedirects rejects ${name} and names the line`, () => {
    const { entries, errors } = parseRedirects(`# header\n/ok /reference/cli\n${line}\n`)
    assert.equal(entries.filter((e) => e.line === 3).length, 0, 'no entry for the bad line')
    const mine = errors.filter((e) => e.startsWith('redirects.txt line 3:'))
    // A carriage return inside the line is the one form that can legitimately
    // show up as an error on that line only.
    assert.ok(mine.length >= 1, `expected an error naming line 3, got ${JSON.stringify(errors)}`)
  })
}

test('parseRedirects rejects a duplicate source naming both lines', () => {
  const { errors } = parseRedirects('/old /reference/cli\n/old /reference/config\n')
  assert.equal(errors.length, 1)
  assert.match(errors[0], /^redirects\.txt line 2: source \/old is already redirected on line 1/)
})

test('parseRedirects: a hostile line does not stop later lines from being checked', () => {
  const { entries, errors } = parseRedirects('//evil /x\n/ok /reference/cli\n/also bad\n')
  assert.deepEqual(entries.map((e) => e.line), [2])
  assert.deepEqual(errors.map((e) => e.slice(0, 22)), ['redirects.txt line 1: ', 'redirects.txt line 3: '])
})

test('a redirect source with a trailing slash cannot be accepted, so it cannot meet the trailing-slash rule', () => {
  for (const line of ['/old/ /reference/cli', '/old// /reference/cli', '/old/. /reference/cli']) {
    assert.equal(parseRedirects(line).entries.length, 0, line)
  }
})
