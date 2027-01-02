// listPages returns pages in navigation order: the order of the sidebar and of
// llms.txt. `_meta.js` key order wins inside a folder; the rest is URL byte order.
import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import remarkFrontmatter from 'remark-frontmatter'
import remarkGfm from 'remark-gfm'
import remarkParse from 'remark-parse'
import { unified } from 'unified'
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
      'https://stain-win.github.io@evil.example',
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

// The Contributing section (D-10). Its pages are read by people who change Gaia,
// so every make target and repository path they name has to exist.
const appDir = fileURLToPath(new URL('..', import.meta.url))
const repoRoot = path.resolve(appDir, '../..')

// What a build leaves behind. A page may name these although git does not have them.
const BUILD_OUTPUTS = ['bin/gaia', 'bin/cross-build', 'bin/guide']
// The folder `git clone` creates: `cd gaia` enters the root of the repository.
const CLONE_DIR = 'gaia'
const SHELL_FENCES = new Set(['', 'sh', 'bash', 'shell', 'console', 'zsh'])
// A file named without a folder is checked too, if it ends like this.
const BARE_FILE = /^[\w.-]+\.(md|json|ya?ml|toml|rs|go|sh|proto|ts|mjs|js|tape|mod|lock)$/
const REPO_LINK = /^https:\/\/github\.com\/stain-win\/gaia\/(?:blob|tree)\/[^/]+\/([^#?]+)/

// The names a `make <name>` command can use.
function makeTargetsOf(makefile) {
  const names = new Set()
  for (const line of makefile.split('\n')) {
    const rule = /^([A-Za-z0-9_-]+(?: +[A-Za-z0-9_-]+)*) *:(?!=)(?! *(?:export|override) )/.exec(line)
    if (rule) for (const name of rule[1].split(/ +/)) names.add(name)
  }
  return names
}

// The repository's files (tracked, or new and not ignored) and their folders.
function repoEntries() {
  const listed = execFileSync('git', ['ls-files', '-z', '--cached', '--others', '--exclude-standard'], {
    cwd: repoRoot,
    encoding: 'utf8',
    maxBuffer: 64 * 1024 * 1024
  })
  const files = listed.split('\0').filter(Boolean)
  const entries = new Set(['.', ...files])
  for (const file of files) {
    for (let dir = path.posix.dirname(file); dir !== '.'; dir = path.posix.dirname(dir)) entries.add(dir)
  }
  return { entries, basenames: new Set(files.map((file) => path.posix.basename(file))) }
}

// The command lines of the shell fences, the inline code spans and the links.
function namedIn(markdown) {
  const found = { blocks: [], links: [] }
  const walk = (node) => {
    if (node.type === 'code' && SHELL_FENCES.has(node.lang ?? '')) found.blocks.push(node.value.split('\n'))
    if (node.type === 'inlineCode') found.blocks.push([node.value])
    if (node.type === 'link') found.links.push(node.url)
    for (const child of node.children ?? []) walk(child)
  }
  walk(unified().use(remarkParse).use(remarkFrontmatter).use(remarkGfm).parse(markdown))
  return found
}

function contributingProblems(markdown, { targets, entries, basenames }) {
  const problems = []
  const exists = (rel) => {
    if (BUILD_OUTPUTS.some((out) => rel === out || rel.startsWith(`${out}/`))) return true
    if (!rel.includes('*')) return entries.has(rel)
    const glob = new RegExp(`^${rel.split('*').map((part) => part.replace(/[.+?^${}()|[\]\\]/g, '\\$&')).join('[^/]*')}$`)
    return [...entries].some((entry) => glob.test(entry))
  }
  const { blocks, links } = namedIn(markdown)
  for (const link of links) {
    const repo = REPO_LINK.exec(link)
    if (repo && !exists(repo[1].replace(/\/$/, ''))) problems.push(`no such path: ${repo[1]}`)
  }
  for (const lines of blocks) {
    let blockDir = '.'
    for (const line of lines) {
      let dir = blockDir
      const command = line.replace(/(^|\s)#\s.*$/, '').replace(/\$\([^)]*\)\S*/g, '')
      for (const segment of command.split(/&&|\|\||[;|]/)) {
        const inSubshell = segment.trim().startsWith('(')
        const words = segment.trim().replace(/^\(+\s*/, '').split(/\s+/).map((word) => word.replace(/^["'(]+|["'),.:]+$/g, '') || word)
        while (/^[A-Za-z_][A-Za-z0-9_]*=/.test(words[0] ?? '')) words.shift()
        if (words[0] === 'make') {
          for (const word of words.slice(1)) {
            if (!word.startsWith('-') && !word.includes('=') && !targets.has(word)) problems.push(`no such make target: ${word}`)
          }
          continue
        }
        for (const word of words) {
          // Not a path of this repository: flags, URLs, site and home paths,
          // variables, placeholders, npm scopes and Go module paths.
          if (/^[-/~$@]|:\/\/|[<>{}=$]|^[\w-]+(\.[\w-]+)*\.(com|org|dev|io)\//.test(word)) continue
          const bare = !word.includes('/')
          if (bare) {
            if (BARE_FILE.test(word) && !basenames.has(word)) problems.push(`no such file: ${word}`)
            continue
          }
          const rel = path.posix.join(dir, word.replace(/\/?\.\.\.$/, '') || '.').replace(/\/$/, '')
          if (!exists(rel)) problems.push(`no such path: ${rel}`)
        }
        if (words[0] === 'cd' && words[1] && words[1] !== CLONE_DIR) {
          dir = path.posix.join(dir, words[1])
          // A target with a slash was checked above as a path.
          if (!words[1].includes('/') && !exists(dir)) problems.push(`no such path: ${dir}`)
          if (!inSubshell && !line.trim().startsWith('(')) blockDir = dir
        }
      }
    }
  }
  return problems
}

const contributing = async () => (await listPages(appDir)).filter((p) => /^\/contributing(\/|$)/.test(p.url))

test('Contributing is the last section of the sidebar and starts with its index and Building from source', async () => {
  const sections = [...new Set((await listPages(appDir)).map((p) => p.url.split('/')[1]))]
  assert.equal(sections.at(-1), 'contributing')
  const urlsInOrder = (await contributing()).map((p) => p.url)
  assert.deepEqual(urlsInOrder.slice(0, 2), ['/contributing', '/contributing/building'])
})

test('every make target and path that a page under /contributing names exists', async () => {
  const pages = await contributing()
  assert.ok(pages.length >= 2, `the section has pages (found ${pages.length})`)
  const repo = { targets: makeTargetsOf(await readFile(path.join(repoRoot, 'Makefile'), 'utf8')), ...repoEntries() }
  const problems = []
  for (const p of pages) {
    const text = await readFile(path.join(appDir, p.file), 'utf8')
    for (const problem of contributingProblems(text, repo)) problems.push(`${p.file}: ${problem}`)
  }
  assert.deepEqual(problems, [])
})

test('the Contributing check reports a make target or path that does not exist', () => {
  const repo = {
    targets: makeTargetsOf('VAR := x\n.PHONY: build test\nbuild cross-build: export A := b\nbuild: protoc\ntest:\n'),
    entries: new Set(['.', 'libs', 'libs/go', 'libs/go/client', 'Makefile', 'proto', 'proto/a.proto']),
    basenames: new Set(['Makefile', 'a.proto'])
  }
  const good = [
    'Run `make build` and read `proto/a.proto`, `proto/*.proto` and [the file](https://github.com/stain-win/gaia/blob/main/proto/a.proto#L1).',
    '',
    '```bash',
    '(cd libs/go && GOWORK=off go test ./client)   # not/a/path',
    'make test && ./bin/gaia version',
    'go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.7',
    'echo $(go env GOPATH)/bin',
    'cd gaia',
    'make test',
    '```'
  ].join('\n')
  assert.deepEqual(contributingProblems(good, repo), [])
  const bad = [
    'Run `make deploy` on `proto/missing.proto`, see `missing.json` and [the file](https://github.com/stain-win/gaia/tree/main/nowhere).',
    '',
    '```bash',
    'cd libs/go',
    'go test ./server',
    'CGO_ENABLED=0 make build lint',
    'cd nowhere-else',
    '```'
  ].join('\n')
  assert.deepEqual(contributingProblems(bad, repo), [
    'no such path: nowhere',
    'no such make target: deploy',
    'no such path: proto/missing.proto',
    'no such file: missing.json',
    'no such path: libs/go/server',
    'no such make target: lint',
    'no such path: libs/go/nowhere-else'
  ])
})
