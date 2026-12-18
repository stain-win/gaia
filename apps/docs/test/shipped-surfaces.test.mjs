// Static gate over the surfaces a reader or an agent copies from (RESEARCH
// Pitfall 9, T-03-37): every `gaia` command they name is a real command in the
// generated CLI reference, and none of them shows an insecure shortcut.
//
// Surfaces: the runnable blocks of every guide spec source (found through
// loadSpecs and runnableBlocks, never a second list of pages), the committed
// skill, the reference Compose file, the systemd unit and the Ansible unit
// template. The shell-level mirror of this check for the CLI's own hints is
// apps/gaia/cmd/hints_test.go.
import assert from 'node:assert/strict'
import { readFile, readdir } from 'node:fs/promises'
import path from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { runnableBlocks } from '../scripts/lib/extract-commands.mjs'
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

/**
 * The command words after each invocation of `gaia` in `text`: for
 * `gaia clients register my-app -o /creds` it is `['clients', 'register', 'my-app']`.
 * Scanning stops at a flag, a placeholder, a quote, a path or file name (anything
 * that is not a plain word), the end of the line (a backslash continuation joins
 * the next one) and after a word that ends a sentence. An invocation with no
 * word after it yields nothing. A `gaia` that is the value of a flag
 * (`sudo -u gaia gaia init`, `useradd --system gaia`) is a user name, not the binary.
 *
 * @param {string} text
 * @returns {string[][]}
 */
export function gaiaCommands(text) {
  const found = []
  for (const line of text.replace(/\\\r?\n/g, ' ').split('\n')) {
    const starts = []
    for (const m of line.matchAll(INVOCATION)) {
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
  ['gaia binary and nothing else', 'a guide comment that says the build context holds "the gaia binary and nothing else"']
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
    '.claude/skills/consuming-gaia-secrets/SKILL.md',
    'deploy/docker/compose.yaml',
    'deploy/systemd/gaia.service',
    'deploy/ansible/roles/gaia/templates/gaia.service.j2'
  ]) {
    out.push({ name: rel, text: await readFile(path.join(repoRoot, rel), 'utf8') })
  }
  return out
}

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
  // The four fixed surfaces each name at least one command, so none of them is skipped silently.
  for (const name of ['SKILL.md', 'compose.yaml', 'gaia.service', 'gaia.service.j2']) {
    const surface = all.find((s) => s.name.endsWith(name))
    assert.ok(surface && gaiaCommands(surface.text).length > 0, `${name} names a command`)
  }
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
