// Static gate over the surfaces a reader or an agent copies from (RESEARCH
// Pitfall 9, T-03-37): every `gaia` command they name is a real command in the
// generated CLI reference, and none of them shows an insecure shortcut.
//
// Surfaces: the runnable blocks of every guide spec source (found through
// loadSpecs and runnableBlocks, never a second list of pages), the committed
// skill, the reference Compose file, the systemd unit and the Ansible unit
// template. The command-existence check also reads every page under
// apps/docs/content (fenced blocks and inline code spans), the deploy READMEs,
// the client-library READMEs (WR-09) and the repository's own. The shell-level mirror of this check
// for the CLI's own hints is apps/gaia/cmd/hints_test.go.
import assert from 'node:assert/strict'
import { readFile, readdir } from 'node:fs/promises'
import path from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { runnableBlocks } from '../scripts/lib/extract-commands.mjs'
import { SKILLS, sourceOf } from '../scripts/lib/skills.mjs'
import { loadSpecs } from '../scripts/run-guide.mjs'

const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const repoRoot = path.resolve(appDir, '..', '..')

// --- gaiaCommands -------------------------------------------------------------

// The ways a shipped surface invokes the binary: `gaia`, a path to it, the
// Ansible variable that holds its path, and the Compose `admin` service whose
// entry point is `gaia` (`docker compose run --rm admin <command>`).
const BINARY = String.raw`(?:\./gaia|/usr/local/bin/gaia|gaia|\{\{\s*gaia_binary_path\s*\}\})`
// The name must not be the tail of a longer word or path (`github.com/x/gaia `, `libgaia `).
const INVOCATION = new RegExp(String.raw`(?<![A-Za-z0-9_./-])${BINARY}(?=[ \t])`, 'g')
const ADMIN_INVOCATION = /(?<![A-Za-z0-9_./-])docker compose run(?:[ \t]+-{1,2}[A-Za-z][\w-]*(?:=\S+)?)*[ \t]+admin(?=[ \t])/g
const WORD = /^[a-z][a-z0-9-]*$/
// Floors for the real-tree check, a little below the measured values.
const FLOOR_FILES = 55
const FLOOR_COMMANDS = 320

/**
 * The command words after each invocation of `gaia` in `text`: for
 * `gaia clients register my-app -o /creds` it is `['clients', 'register', 'my-app']`.
 * Scanning stops at a flag, a placeholder, a quote, a path or file name (anything
 * that is not a plain word), the end of the line (a backslash continuation joins
 * the next one) and after a word that ends a sentence. An invocation with no
 * word after it yields nothing. A `gaia` that is the value of a flag
 * (`sudo -u gaia gaia init`, `useradd --system gaia`) is a user name, not the binary.
 *
 * `binary: false` reads only the Compose `admin` form.
 *
 * @param {string} text
 * @param {{ binary?: boolean }} [options]
 * @returns {string[][]}
 */
export function gaiaCommands(text, { binary = true } = {}) {
  const found = []
  for (const line of text.replace(/\\\r?\n/g, ' ').split('\n')) {
    const starts = []
    for (const m of binary ? line.matchAll(INVOCATION) : []) {
      const before = line.slice(0, m.index).trimEnd()
      const previous = before.slice(before.lastIndexOf(' ') + 1)
      if (previous.startsWith('-')) continue
      starts.push(m.index + m[0].length)
    }
    for (const m of line.matchAll(ADMIN_INVOCATION)) starts.push(m.index + m[0].length)
    for (const start of starts.sort((a, b) => a - b)) {
      const words = []
      for (const token of line.slice(start).split(/[ \t]+/).filter(Boolean)) {
        const trimmed = token.replace(/[.,;:)'"`!?&]+$/, '')
        if (!WORD.test(trimmed)) break
        words.push(trimmed)
        if (trimmed !== token) break
      }
      if (words.length > 0) found.push(words)
    }
  }
  return found
}

/**
 * Why `words` is not a command in `known` (a set of `clients register` style
 * paths), or undefined when it is. A leftover word after a command that has
 * subcommands is an unknown subcommand; after a leaf command it is an argument.
 */
export function unresolved(words, known) {
  let depth = words.length
  while (depth > 0 && !known.has(words.slice(0, depth).join(' '))) depth--
  if (depth === 0) return `unknown command ${JSON.stringify(words[0])}`
  const command = words.slice(0, depth).join(' ')
  const leftover = words.slice(depth)
  const hasSubcommands = [...known].some((k) => k.startsWith(`${command} `))
  if (hasSubcommands && leftover.length > 0) return `unknown subcommand ${JSON.stringify(leftover[0])} of "gaia ${command}"`
  return undefined
}

// Prose in a comment that reads like a command: the word after the product name
// is a noun. Key: the phrase exactly as gaiaCommands reports it, so an entry never
// hides a real stale command elsewhere. Value: why it is prose. Mirrors
// hintAllowlist in apps/gaia/cmd/hints_test.go.
const PROSE = new Map([
  ['gaia binary at', 'the Compose file and guide say where "the Linux gaia binary at bin/gaia" goes'],
  ['gaia binary and nothing else', 'a guide comment that says the build context holds "the gaia binary and nothing else"'],
  ['gaia subcommand fits your situation', 'the generated root help says "Which gaia subcommand fits your situation"; the reference index page carries it (mirrors hintAllowlist in apps/gaia/cmd/hints_test.go)'],
  ['gaia policy not found for client', 'the error table quotes the daemon message "policy not found for client" as it is printed'],
  ['gaia policy access cannot be evaluated', 'the error table quotes the doctor message "policy access cannot be evaluated" as it is printed'],
  ['gaia policy access for', 'the error table quotes the doctor message "policy access for <client> could not be verified" as it is printed']
])

const FORBIDDEN = [
  { pattern: /--unsafe/, name: '--unsafe' },
  { pattern: /gaia dev\b/, name: 'gaia dev' },
  { pattern: /GAIA_PASSPHRASE=/, name: 'GAIA_PASSPHRASE=' }
]

test('gaiaCommands reads the invocations a shipped surface can contain', () => {
  const cases = [
    ['gaia start --config /etc/gaia/gaia-config.yaml', [['start']]],
    ['./gaia unlock', [['unlock']]],
    ['ExecStart=/usr/local/bin/gaia start --config /etc/gaia/gaia-config.yaml', [['start']]],
    ['ExecStart={{ gaia_binary_path }} start --config {{ gaia_config_file }}', [['start']]],
    // a command with a flag value: scanning stops at the flag, the argument stays
    ['gaia clients register my-app -o /creds --policy /seed/policy.json --json', [['clients', 'register', 'my-app']]],
    // a line continuation joins the next line, whatever the indentation
    ['gaia clients register my-app \\\n    -o /creds \\\n    --json', [['clients', 'register', 'my-app']]],
    // a word that is not a subcommand is still reported, for the resolver to reject
    ['gaia clients bogus', [['clients', 'bogus']]],
    ['gaia secrets import /seed/secrets.json', [['secrets', 'import']]],
    ['sudo -u gaia gaia init --passphrase-file /etc/gaia/passphrase', [['init']]],
    ['docker compose run --rm admin doctor --client my-service --json', [['doctor']]],
    ['docker compose run --rm -T admin secrets import /seed/s.json', [['secrets', 'import']]],
    ['gaia certs generate --server-name daemon -o /etc/gaia/certs\ngaia init --auto-certs', [['certs', 'generate'], ['init']]],
    ['run gaia unlock.', [['unlock']]],
    ['"CMD-SHELL", "gaia status | grep -q unlocked"', [['status']]],
    // none of these invokes the binary
    ['User=gaia', []],
    ['useradd --system --home /var/lib/gaia gaia', []],
    ['sudo -u gaia sh -c true', []],
    ['git clone https://github.com/stain-win/gaia ', []],
    ['Gaia daemon is locked', []],
    ['See gaia-config.template.yaml', []],
    ['gaia --config /path/to/gaia-config.yaml', []],
    ['gaia <command>', []]
  ]
  for (const [text, want] of cases) assert.deepEqual(gaiaCommands(text), want, JSON.stringify(text))
})

test('unresolved accepts real commands and rejects stale ones, including an unknown subcommand of a real group', () => {
  const known = new Set(['start', 'unlock', 'clients', 'clients register', 'secrets', 'secrets import'])
  for (const good of [['start'], ['clients'], ['clients', 'register'], ['clients', 'register', 'my-app'], ['secrets', 'import', 'file']]) {
    assert.equal(unresolved(good, known), undefined, good.join(' '))
  }
  for (const bad of [['daemon', 'start'], ['clients', 'bogus'], ['secrets', 'add'], ['nonexistent']]) {
    assert.ok(unresolved(bad, known), bad.join(' '))
  }
})

// --- fenced blocks and inline spans ----------------------------------------------

/**
 * Splits markdown into the text of its fenced code blocks, the text of its inline
 * code spans (one per span) and the prose left over (spans blanked out). A fence
 * opens with three or more backticks or tildes and closes with the same
 * character at least as long.
 *
 * @param {string} markdown
 * @returns {{ fenced: string, prose: string, spans: string[] }}
 */
export function splitCode(markdown) {
  const fenced = []
  const prose = []
  let open = null
  for (const line of markdown.split('\n')) {
    if (open) {
      const close = /^\s{0,3}(`{3,}|~{3,})\s*$/.exec(line)
      if (close && close[1][0] === open.char && close[1].length >= open.len) open = null
      else fenced.push(line)
      continue
    }
    const start = /^\s{0,3}(`{3,}|~{3,})/.exec(line)
    if (start) {
      open = { char: start[1][0], len: start[1].length }
      continue
    }
    prose.push(line)
  }
  const SPAN = /(?<!`)`([^`\n]+)`(?!`)/g
  const text = prose.join('\n')
  const spans = [...text.matchAll(SPAN)].map((m) => m[1])
  return { fenced: fenced.join('\n'), prose: text.replace(SPAN, ' '), spans }
}

/**
 * The command words a span names. Besides the invocations gaiaCommands finds in
 * it, a span whose first word is a top-level command (`policy list`, the WR-09
 * prose shape: the product name is left out) is read as if `gaia` preceded it.
 *
 * @param {string} span
 * @param {Set<string>} known
 * @returns {string[][]}
 */
export function spanCommands(span, known) {
  const found = gaiaCommands(span)
  const first = span.trim().split(/\s+/)[0]
  if (first && !first.includes(' ') && WORD.test(first) && known.has(first)) found.push(...gaiaCommands(`gaia ${span.trim()}`))
  return found
}

/**
 * The commands unfenced prose names. A bare `gaia` in a sentence is ambiguous
 * ("gaia is a daemon"), so only an invocation whose first word is a real
 * top-level command counts; the Compose `admin` form is unambiguous and always counts.
 *
 * @param {string} prose
 * @param {Set<string>} known
 * @returns {string[][]}
 */
export function proseCommands(prose, known) {
  return [...gaiaCommands(prose, { binary: false }), ...gaiaCommands(prose).filter((words) => known.has(words[0]))]
}

// --- the shipped surfaces ------------------------------------------------------

async function cliCommands() {
  const dir = path.join(appDir, 'content', 'reference', 'cli')
  const known = new Set()
  for (const file of await readdir(dir)) {
    if (!file.endsWith('.md')) continue
    const title = /^title:\s*"gaia ([a-z][a-z0-9 -]*)"$/m.exec(await readFile(path.join(dir, file), 'utf8'))
    if (title) known.add(title[1])
  }
  return known
}

// Each surface: a name for the failure message and the text to scan.
async function surfaces() {
  const out = []
  for (const { name, sourcePath } of await loadSpecs()) {
    const markdown = await readFile(sourcePath, 'utf8')
    const rel = path.relative(appDir, sourcePath)
    const blocks = runnableBlocks(markdown, rel)
    out.push({ name: `${rel} (runnable blocks of spec ${name})`, text: blocks.map((b) => b.code).join('\n') })
  }
  for (const rel of [
    ...SKILLS.map(sourceOf),
    'deploy/docker/compose.yaml',
    'deploy/systemd/gaia.service',
    'deploy/ansible/roles/gaia/templates/gaia.service.j2'
  ]) {
    out.push({ name: rel, text: await readFile(path.join(repoRoot, rel), 'utf8') })
  }
  return out
}

async function walk(dir, keep) {
  const out = []
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name)
    if (entry.isDirectory()) out.push(...(await walk(full, keep)))
    else if (keep(entry.name)) out.push(full)
  }
  return out.sort()
}

// The surfaces of the command-existence check only: every docs page, the deploy
// READMEs, the library READMEs and the repository's own. Separate from surfaces() on purpose: the
// generated reference documents --unsafe and `gaia dev`, so this set must not
// feed the forbidden-pattern test, and neither must the READMEs that show dev mode.
async function commandSurfaces() {
  const files = [
    ...(await walk(path.join(appDir, 'content'), (n) => n.endsWith('.md') || n.endsWith('.mdx'))),
    ...(await walk(path.join(repoRoot, 'deploy'), (n) => n === 'README.md')),
    ...['go', 'js', 'rust'].map((lib) => path.join(repoRoot, 'libs', lib, 'README.md')),
    ...['README.md', 'apps/gaia/README.md', 'libs/js/QUICKSTART.md'].map((rel) => path.join(repoRoot, rel))
  ]
  const out = []
  for (const file of files) {
    out.push({ name: path.relative(repoRoot, file), ...splitCode(await readFile(file, 'utf8')) })
  }
  return out
}

/** Problems found in `docs` (commandSurfaces() output) against `known`; `seen` counts the commands resolved. */
export function checkCommands(docs, known) {
  const problems = new Set()
  let seen = 0
  const check = (name, words, where) => {
    if (PROSE.has(`gaia ${words.join(' ')}`)) return
    seen++
    const why = unresolved(words, known)
    if (why) problems.add(`${name}: \`gaia ${words.join(' ')}\` is not a command (${why}) in ${where}`)
  }
  for (const { name, fenced, prose, spans } of docs) {
    for (const words of gaiaCommands(fenced)) check(name, words, 'a fenced block')
    for (const words of proseCommands(prose, known)) check(name, words, 'prose')
    for (const span of spans) for (const words of spanCommands(span, known)) check(name, words, 'an inline code span')
  }
  return { problems: [...problems], seen }
}

test('the old README admin block yields two problems and one resolved command', async () => {
  const known = await cliCommands()
  const old = 'docker compose run --rm admin status\ndocker compose run --rm admin clients list\ndocker compose run --rm admin secrets list\n'
  const { problems, seen } = checkCommands([{ name: 'fixture.md', ...splitCode('```sh\n' + old + '```\n') }], known)
  assert.equal(seen, 3)
  assert.equal(problems.length, 2, problems.join('\n'))
  assert.match(problems[0], /fixture\.md.*clients list.*unknown subcommand "list"/)
  assert.match(problems[1], /fixture\.md.*secrets list.*unknown subcommand "list"/)
})

test('an inline span that names a group and an unknown subcommand is reported, real ones are not', async () => {
  const known = await cliCommands()
  const doc = (md) => checkCommands([{ name: 'fixture.md', ...splitCode(md) }], known)
  assert.equal(doc('Run `clients list` to see them.').problems.length, 1)
  // a bare invocation in a sentence: a real command word starts it, or it is the Compose admin form
  assert.equal(doc('Then run gaia clients list to see them.').problems.length, 1)
  assert.equal(doc('Then run docker compose run --rm admin secrets list to see them.').problems.length, 1)
  assert.equal(doc('gaia is a daemon, and gaia needs a passphrase.').problems.length, 0)
  assert.equal(doc('Run `gaia secrets list` to see them.').problems.length, 1)
  assert.equal(doc('for example `status`, `policy list` or `clients register`.').problems.length, 0)
  assert.equal(doc('edit `config.yaml`, then `secrets` and `/etc/gaia`').problems.length, 0)
  // a span that is only a real top-level word is accepted and counted
  assert.deepEqual(doc('`status`'), { problems: [], seen: 1 })
})

test('splitCode separates fenced blocks from inline spans', () => {
  const md = 'Use `a b` here.\n\n```sh\ngaia status\n```\n\n~~~\nraw `x`\n~~~\nAnd `c`.\n'
  assert.deepEqual(splitCode(md), { fenced: 'gaia status\nraw `x`', prose: 'Use   here.\n\n\nAnd  .\n', spans: ['a b', 'c'] })
})

test('every gaia command a shipped surface names is a page of the generated CLI reference', async () => {
  const known = await cliCommands()
  assert.ok(known.has('clients register') && known.has('doctor'), `the CLI reference has its pages: ${[...known].join(', ')}`)
  const all = await surfaces()
  assert.ok(all.length >= 9, `scanned ${all.length} surfaces: the guide specs plus the skill, the Compose file and two unit files`)
  const problems = []
  let seen = 0
  for (const { name, text } of all) {
    for (const words of gaiaCommands(text)) {
      if (PROSE.has(`gaia ${words.join(' ')}`)) continue
      seen++
      const why = unresolved(words, known)
      if (why) problems.push(`${name}: \`gaia ${words.join(' ')}\` is not a command (${why})`)
    }
  }
  assert.ok(seen >= 40, `only ${seen} commands found: the scan is not reading the surfaces`)
  assert.deepEqual(problems, [])
  // Every listed skill and the three fixed files each name at least one command, so none is skipped silently.
  for (const name of [...SKILLS.map(sourceOf), 'compose.yaml', 'gaia.service', 'gaia.service.j2']) {
    const surface = all.find((s) => s.name.endsWith(name))
    assert.ok(surface && gaiaCommands(surface.text).length > 0, `${name} names a command`)
  }
})

test('every command in every docs page, deploy README and library README is a page of the generated CLI reference', async () => {
  const known = await cliCommands()
  const docs = await commandSurfaces()
  assert.ok(docs.length >= FLOOR_FILES, `read only ${docs.length} files: the walk is broken`)
  for (const must of ['README.md', 'apps/gaia/README.md', 'libs/js/QUICKSTART.md', 'deploy/docker/README.md', 'deploy/ansible/README.md', 'libs/go/README.md', 'libs/js/README.md', 'libs/rust/README.md', 'apps/docs/content/deployment/docker-compose.md']) {
    assert.ok(docs.some((d) => d.name === must), `${must} is read`)
  }
  const { problems, seen } = checkCommands(docs, known)
  assert.ok(seen >= FLOOR_COMMANDS, `only ${seen} commands found: the scan is not reading the pages`)
  assert.deepEqual(problems, [])
})

test('no shipped surface shows --unsafe, gaia dev or an inline passphrase', async () => {
  const problems = []
  for (const { name, text } of await surfaces()) {
    for (const { pattern, name: what } of FORBIDDEN) {
      const line = text.split('\n').findIndex((l) => pattern.test(l))
      if (line >= 0) problems.push(`${name}: contains ${what} (line ${line + 1} of the scanned text)`)
    }
  }
  assert.deepEqual(problems, [])
})

test('the forbidden patterns do match what they are meant to catch', () => {
  const sample = 'gaia start --unsafe\ngaia dev\nGAIA_PASSPHRASE=hunter2 gaia unlock\nEnvironment=GAIA_PASSPHRASE_FILE=/etc/gaia/passphrase'
  const hits = FORBIDDEN.filter(({ pattern }) => pattern.test(sample)).map((f) => f.name)
  assert.deepEqual(hits, ['--unsafe', 'gaia dev', 'GAIA_PASSPHRASE='])
  assert.ok(!FORBIDDEN[2].pattern.test('Environment=GAIA_PASSPHRASE_FILE=/etc/gaia/passphrase'), 'the file variable is the safe form')
})
