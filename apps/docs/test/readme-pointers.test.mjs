// Shape and link checks for every README that only points at the docs site. Such a
// file is copied into release archives and package pages, where it cannot be
// edited later, so each link has to be the default docs host followed by a path
// the site has published. A plan that reduces a README adds a row to REDUCED.
// The last tests look at every tracked file for a link to a heading such a
// README no longer has, or to a documentation file that was removed.
import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { existsSync } from 'node:fs'
import { lstat, readFile } from 'node:fs/promises'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

const APP_DIR = fileURLToPath(new URL('..', import.meta.url))
const REPO_ROOT = path.resolve(APP_DIR, '..', '..')
const { defaultDocsHost: HOST } = JSON.parse(await readFile(path.join(APP_DIR, 'generated', 'site.json'), 'utf8'))
const PUBLISHED = new Set(
  (await readFile(path.join(APP_DIR, 'urls.manifest'), 'utf8'))
    .split('\n')
    .filter((line) => line.startsWith('/'))
    .map((line) => HOST + line)
)

/** A pointer that holds the title and one sentence naming the page it moved to. */
const moved = (file, title, page, route) => ({
  file,
  headings: [title],
  codeBlocks: 0,
  images: [],
  paragraph: `This documentation moved to [${page}](${HOST}${route}).`,
  links: [[page, route]]
})

// `headings` are all the headings the file may hold, in order. `images` are all
// its images, in order, so a badge is one too many. `links` are the text and the
// published path of each docs link. `command`, on a row that has one, is all that
// the code block may hold.
const REDUCED = [
  {
    file: 'README.md',
    headings: ['# Gaia', '## Documentation', '## License'],
    codeBlocks: 0,
    images: ['gaia_logo_transparent.png', './demo/gaia-demo.gif'],
    paragraph:
      'Gaia is a self-hosted secrets management daemon. It stores secrets encrypted at rest and serves them to registered clients over mTLS, with a TUI and a CLI for administration.',
    links: [
      ['Quickstart', '/quickstart'],
      ['Install and verify', '/operations/install'],
      ['Deployment', '/deployment'],
      ['Integrations', '/integrations'],
      ['Agent skills', '/skills'],
      ['Reference', '/reference'],
      ['Troubleshooting', '/troubleshooting']
    ]
  },
  {
    file: 'libs/go/README.md',
    headings: ['# Gaia Go Client Library', '## License'],
    codeBlocks: 1,
    command: 'go get github.com/stain-win/gaia/libs/go',
    images: [],
    paragraph: 'Go client library for Gaia, a self-hosted secrets management daemon.',
    links: [['Go integration guide', '/integrations/go']]
  },
  {
    file: 'libs/rust/README.md',
    headings: ['# Gaia Client Library (Rust)', '## License'],
    codeBlocks: 1,
    command: 'cargo add gaia-client',
    images: [],
    paragraph: 'Rust client library for Gaia, a self-hosted secrets management daemon.',
    links: [['Rust and Actix integration guide', '/integrations/rust-actix']]
  },
  {
    file: 'libs/js/README.md',
    headings: ['# @stain-win/gaia-client', '## License'],
    codeBlocks: 1,
    command: 'npm install @stain-win/gaia-client',
    images: [],
    paragraph: 'JavaScript and TypeScript client library for Gaia, a self-hosted secrets management daemon.',
    links: [['Next.js integration guide', '/integrations/nextjs']]
  },
  {
    file: 'apps/gaia/README.md',
    headings: ['# Gaia'],
    codeBlocks: 0,
    images: [],
    paragraph: `This documentation moved to [Gaia documentation](${HOST}/).`,
    links: [['Gaia documentation', '/']]
  },
  moved('deploy/docker/README.md', '# Gaia Docker Environment Setup', 'Deploy with Docker Compose', '/deployment/docker-compose'),
  moved('deploy/ansible/README.md', '# Gaia Ansible Deployment', 'Deploy with Ansible', '/deployment/ansible'),
  moved('examples/README.md', '# Examples', 'Examples', '/contributing/examples'),
  moved('libs/rust/proto/README.md', '# Protocol Buffer Definitions', 'Building from source', '/contributing/building'),
  moved('apps/docs/README.md', '# Gaia docs site', 'Working on the docs site', '/contributing/docs-site')
]

/** The headings and code blocks of a Markdown file, the text of its fenced blocks and its lines outside code. */
function outline(text) {
  const headings = []
  const prose = []
  const fenced = []
  let codeBlocks = 0
  let fence = ''
  let previous = ''
  let indented = false
  for (const line of text.split('\n')) {
    const mark = line.match(/^\s*(`{3,}|~{3,})/)?.[1]
    if (fence) {
      if (mark?.startsWith(fence)) fence = ''
      else fenced[fenced.length - 1].push(line)
      continue
    }
    if (mark) {
      fence = mark
      fenced.push([])
      codeBlocks++
      previous = ''
      continue
    }
    const deep = /^( {4}|\t)/.test(line)
    if (deep && (indented || previous.trim() === '')) {
      if (!indented) codeBlocks++
      indented = true
      continue
    }
    if (line.trim() !== '') indented = false
    prose.push(line)
    const atx = line.match(/^ {0,3}(#{1,6})\s+(.*?)\s*$/)
    if (atx) headings.push(`${atx[1]} ${atx[2]}`)
    else if (/^ {0,3}(=+|-+)\s*$/.test(line) && previous.trim() !== '') headings.push(`underlined: ${previous.trim()}`)
    for (const html of line.matchAll(/<h([1-6])[\s>]/gi)) headings.push(`<h${html[1]}>`)
    codeBlocks += line.match(/<pre[\s>]/gi)?.length ?? 0
    previous = line
  }
  return { headings, codeBlocks, fenced: fenced.map((lines) => lines.join('\n')), prose: prose.join('\n') }
}

const targets = (text, pattern) => [...text.matchAll(pattern)].map((m) => m.slice(1).find((g) => g !== undefined))

/** Everything wrong with the text of one reduced file, described by its row. */
function problems(text, spec) {
  const found = []
  const { headings, codeBlocks, fenced, prose } = outline(text)
  if (headings.join('\n') !== spec.headings.join('\n'))
    found.push(`headings are ${JSON.stringify(headings)}, not ${JSON.stringify(spec.headings)}`)
  if (codeBlocks !== spec.codeBlocks) found.push(`${codeBlocks} code blocks, not ${spec.codeBlocks}`)
  if (spec.command && fenced.join('\n') !== spec.command)
    found.push(`the install command is ${JSON.stringify(fenced)}, not ${JSON.stringify(spec.command)}`)

  const images = targets(prose, /!\[[^\]]*\]\(\s*<?([^)\s>]+)|<img\b[^>]*?\ssrc\s*=\s*["']([^"']*)["']/gi)
  if (images.join('\n') !== spec.images.join('\n'))
    found.push(`images are ${JSON.stringify(images)}, not ${JSON.stringify(spec.images)}`)

  // Link targets in every form, and bare addresses, which GitHub links by itself.
  const linked = targets(
    prose,
    /\]\(\s*<?([^)\s>]+)|^ {0,3}\[[^\]]+\]:\s*<?([^\s>]+)|\b(?:href|src|srcset)\s*=\s*["']([^"']*)["']/gim
  )
  const bare = targets(prose, /(https?:\/\/[^\s"'<>()[\]`]+)/gi).map((url) => url.replace(/[.,;:!]+$/, ''))
  for (const target of new Set([...linked, ...bare])) {
    if (/^([a-z][a-z0-9+.-]*:|\/\/)/i.test(target)) {
      if (!PUBLISHED.has(target)) found.push(`${target} is not ${HOST} followed by a path in urls.manifest`)
      continue
    }
    const relative = target.split('#')[0]
    const resolved = path.resolve(REPO_ROOT, path.dirname(spec.file), relative)
    if (!relative || !resolved.startsWith(REPO_ROOT + path.sep) || !existsSync(resolved))
      found.push(`${target} names no file of the repository`)
  }

  if (spec.paragraph && !prose.split('\n').includes(spec.paragraph)) found.push('the paragraph is not the fixed copy on one line')
  const links = [...prose.matchAll(/(?<!!)\[([^\]]*)\]\(([^)\s]*)\)/g)]
    .filter(([, , url]) => url.startsWith('http'))
    .map(([, label, url]) => `[${label}](${url})`)
  const wanted = spec.links.map(([label, route]) => `[${label}](${HOST}${route})`)
  if (links.join('\n') !== wanted.join('\n')) found.push(`docs links are ${JSON.stringify(links)}, not ${JSON.stringify(wanted)}`)
  return found
}

for (const spec of REDUCED) {
  test(`${spec.file} is a pointer to the docs site`, async () => {
    // One string: node's TAP reporter writes an array of quoted messages as invalid YAML.
    assert.equal(problems(await readFile(path.join(REPO_ROOT, spec.file), 'utf8'), spec).join('\n'), '')
  })
}

// The harness README stays long, as its grading rules are only in the repository,
// so it has no row above. Its links into the site are still checked.
test('the docs links of the harness README are published pages', async () => {
  const text = await readFile(path.join(REPO_ROOT, 'harness/core-value/README.md'), 'utf8')
  const links = targets(text, /\]\((https?:\/\/[^)\s]+)/g)
  assert.ok(links.includes(`${HOST}/contributing/core-value-harness`), 'the link to the overview page')
  assert.equal(links.filter((url) => !PUBLISHED.has(url)).join('\n'), '')
})

// A pointer with one command and one guide link, to show what the checks refuse.
const SAMPLE = {
  file: 'README.md',
  headings: ['# Title', '## License'],
  codeBlocks: 1,
  command: 'go get example.test/pkg',
  images: [],
  links: [['Guide', '/integrations/go']]
}
const GOOD = [
  '# Title',
  '',
  '```sh',
  'go get example.test/pkg',
  '```',
  '',
  `[Guide](${HOST}/integrations/go)`,
  '',
  '## License',
  '',
  'See [LICENSE](LICENSE).',
  ''
].join('\n')

test('the checks pass a pointer that keeps the shape', () => {
  assert.match(HOST, /^https:\/\/[^/]+$/)
  assert.ok(PUBLISHED.size > 20, `${PUBLISHED.size} published addresses: the manifest was not read`)
  assert.deepEqual(problems(GOOD, SAMPLE), [])
})

const refused = (added, because) => {
  const found = problems(`${GOOD}\n${added}\n`, SAMPLE)
  assert.ok(found.some((p) => because.test(p)), `${JSON.stringify(added)} gave ${JSON.stringify(found)}`)
}

test('a link that is not the docs host followed by a published path is refused', () => {
  for (const url of [
    'https://docs.example.test/quickstart',
    `${HOST}.example.test/quickstart`,
    `${HOST.replace('https:', 'http:')}/quickstart`,
    `${HOST}/no-such-page`,
    `${HOST}/quickstart/`,
    `${HOST}/quickstart#top`,
    `${HOST}/quickstart?q=1`
  ]) {
    for (const added of [`[x](${url})`, `<a href="${url}">x</a>`, `See ${url} for more.`, `[x]: ${url}`])
      refused(added, /is not .* followed by a path/)
  }
  refused('[x](//docs.example.test/quickstart)', /is not .* followed by a path/)
})

test('a relative link to a file that does not exist is refused', () => {
  for (const added of ['[x](NO-SUCH-FILE)', '[x](documentation/no-such.md#part)', '[x](../outside)', '[x](#license)'])
    refused(added, /names no file of the repository/)
})

test('another package name or a second line in the install command is refused', () => {
  for (const command of ['go get example.test/pkgx', 'go get example.test/pkg\ngo mod tidy']) {
    const found = problems(GOOD.replace('go get example.test/pkg', command), SAMPLE)
    assert.ok(found.some((p) => /the install command is/.test(p)), `${JSON.stringify(command)} gave ${JSON.stringify(found)}`)
  }
})

test('a badge, a second code block and an API heading are refused', () => {
  refused('[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)', /images are/)
  refused('<img src="https://img.shields.io/badge/Go-1.26-blue">', /images are/)
  for (const added of ['```go\nclient.New()\n```', '~~~\nx\n~~~', '<pre>x</pre>', '\n    indented code'])
    refused(added, /2 code blocks, not 1/)
  for (const added of ['## API', '#### API Reference', 'API\n---', '<h2>API</h2>']) refused(added, /headings are/)
})

// The repository's address, and the name of a README, are put together here so
// that the cases below are not found by the scan of this file.
const REPOSITORY = ['https://github.com', 'stain-win', 'gaia'].join('/')
const NAME = 'README.md'

// Documentation files that no longer exist.
const REMOVED = new RegExp([['QUICK', 'START\\.md'], ['technical_', 'documentation'], ['security-and-deploy-', 'review']].map((parts) => parts.join('')).join('|'))

// The anchor GitHub gives a heading.
const anchorOf = (heading) =>
  heading.replace(/^#+ /, '').toLowerCase().replace(/[^\p{L}\p{N} _-]/gu, '').replace(/ /g, '-')

/** Whether `target`, written in the file `from`, names a heading a reduced README does not have. */
function goneHeading(from, target) {
  const [address, anchor] = target.split('#')
  if (!anchor || !address) return false
  const inRepository = address.startsWith(REPOSITORY)
    ? address.slice(REPOSITORY.length).match(/^(?:\/(?:blob|tree)\/[^/]+)?(?:\/(.*?))?\/?$/)
    : null
  if (!inRepository && /^[a-z][a-z0-9+.-]*:/i.test(address)) return false

  // A relative target is read from the file's folder, and from the root when
  // there is nothing there.
  const paths = inRepository
    ? [inRepository[1] ?? '']
    : [path.posix.join(path.posix.dirname(from), address), path.posix.normalize(address)]
  const named = paths.find((p) => existsSync(path.join(REPO_ROOT, p)))
  if (named === undefined) return false
  const folder = !named.endsWith('.md')
  const file = folder ? path.posix.join(named, NAME) : named
  const row = REDUCED.find((spec) => spec.file === file)
  if (!row) return false
  // `#readme` on a folder or repository page is the README as a whole.
  if (folder && anchor === 'readme') return false
  return !row.headings.map(anchorOf).includes(anchor)
}

/** The numbers of the lines of `text`, a file at `from`, that send a reader to a heading or file that is gone. */
function staleLines(from, text) {
  return text.split('\n').flatMap((line, i) => {
    const links = /\.mdx?$/.test(from)
      ? targets(line, /\]\(\s*<?([^)\s>]+)|^ {0,3}\[[^\]]+\]:\s*<?([^\s>]+)|\bhref\s*=\s*["']([^"']*)["']/gi)
      : []
    const written = line.match(/(?:https:\/\/github\.com\/stain-win\/gaia[\w./-]*|[\w./-]*README\.md)#[\w-]+/g) ?? []
    return REMOVED.test(line) || [...links, ...written].some((target) => goneHeading(from, target)) ? [i + 1] : []
  })
}

test('a link to a heading that a reduced README no longer has is found', () => {
  const stale = (from, text) => staleLines(from, text).length === 1
  assert.ok(stale('CLAUDE.md', `See deploy/docker/${NAME}#certificates.`))
  assert.ok(stale('deploy/systemd/notes.md', `[x](../docker/${NAME}#certificates)`))
  assert.ok(stale('Makefile', `# ${REPOSITORY}#features`))
  assert.ok(stale('package.json', `"${REPOSITORY}/blob/main/libs/js/${NAME}#api"`))
  assert.ok(stale('docs.md', `[x](libs/rust#installation)`))
  assert.ok(stale('docs.md', `[x](libs/js/${['QUICK', 'START.md'].join('')})`))

  assert.ok(!stale('CLAUDE.md', `[x](${NAME}#license)`), 'a heading that is still there')
  assert.ok(!stale('package.json', `"${REPOSITORY}#readme"`), 'the README as a whole')
  assert.ok(!stale('harness/core-value/run.sh', `${NAME}#known-limits`), 'a README that was not reduced')
  assert.ok(!stale('CLAUDE.md', `[x](https://example.com/${NAME}#api)`), 'another site')
})

test('no tracked file outside .planning/ sends a reader to a heading or a documentation file that is gone', async () => {
  const tracked = execFileSync('git', ['ls-files', '-z'], { cwd: REPO_ROOT, encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 })
    .split('\0')
    .filter((file) => file && !file.startsWith('.planning/'))
  assert.ok(tracked.includes(NAME), 'git listed no repository files')

  const found = []
  for (const file of tracked) {
    const full = path.join(REPO_ROOT, file)
    const stat = await lstat(full).catch(() => null)
    if (!stat?.isFile()) continue
    for (const line of staleLines(file, await readFile(full, 'utf8'))) found.push(`${file}:${line}`)
  }
  assert.equal(found.join('\n'), '')
})
