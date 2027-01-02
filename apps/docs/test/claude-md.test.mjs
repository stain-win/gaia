// The root CLAUDE.md holds the instructions an agent follows in this repository.
// A rule dropped from it stops being followed, so the two security tables are
// compared cell by cell with the copies below (ROADMAP.md, Carried Constraints,
// checks plans against the first one), and the rules and sections that must stay
// are named. Changing a rule means changing it here too, on purpose.
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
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
const TEXT = await readFile(path.join(REPO_ROOT, 'CLAUDE.md'), 'utf8')

const BOUNDARIES = [
  ['Concern', 'Safe mode', 'Unsafe mode'],
  ['AES-256-GCM encryption at rest', 'Yes', 'Yes (unchanged)'],
  ['mTLS transport', 'Yes', 'Yes (unchanged)'],
  ['Memory wiping (`secutil.WipeBytes`)', 'Yes', 'Yes (unchanged)'],
  ['Audit logging', 'Yes', 'Yes (unchanged)'],
  ['scrypt (key derivation)', '`N=2^17` (strong)', '`N=2^15` (faster, via `DeriveKeyLegacy`)'],
  ['Passphrase entropy check', 'Enforced', 'Bypassed'],
  ['Rate-limiting on unlock', 'Yes', 'Yes (unchanged)'],
  ['DB flag sticky', 'N/A', 'Written at init; checked at every start']
]

const MATRIX = [
  ['DB has `unsafeModeKey`', '`--unsafe` flag passed', 'Action'],
  ['No', 'No', 'Normal safe start — proceed'],
  ['No', 'Yes', 'Error: db is safe, cannot start unsafe'],
  ['Yes', 'No', 'Error: db is unsafe, must pass `--unsafe`'],
  ['Yes', 'Yes', 'Unsafe start — proceed with warning']
]

/** The text of a `##` section, from its heading to the next heading of that level. */
function section(heading) {
  const lines = TEXT.split('\n')
  const start = lines.indexOf(`## ${heading}`)
  if (start < 0) return ''
  const end = lines.findIndex((line, i) => i > start && /^## /.test(line))
  return lines.slice(start, end < 0 ? undefined : end).join('\n')
}

/** Every table of a text, as rows of trimmed cells without the separator row. */
function tables(text) {
  const found = [[]]
  for (const line of text.split('\n')) {
    if (!line.startsWith('|')) {
      if (found.at(-1).length) found.push([])
      continue
    }
    const cells = line.split('|').slice(1, -1).map((cell) => cell.trim())
    if (!cells.every((cell) => /^:?-+:?$/.test(cell))) found.at(-1).push(cells)
  }
  return found.filter((table) => table.length)
}

const flat = (text) => text.replace(/\s+/g, ' ')
const missing = (text, phrases) => phrases.filter((phrase) => !flat(text).includes(phrase)).join('\n')

test('the two security tables are in the Security rules section, row for row', () => {
  const found = tables(section('Security rules'))
  assert.equal(JSON.stringify(found), JSON.stringify([BOUNDARIES, MATRIX]))
})

test('the Security rules section keeps the sentences that go with the tables', () => {
  assert.equal(
    missing(section('Security rules'), [
      'Security Boundaries',
      'The unsafe flag must **never** disable mTLS, skip certificate generation, or remove memory wiping. Those features must remain fully active.',
      '**There is no migration path from unsafe to safe.** If a developer needs a production database they must run `gaia init` fresh (without `--unsafe`).',
      'No config file or environment variable may enable unsafe mode',
      'Do not invent new crypto parameters',
      'are created with mode 0700',
      'It never tries both.'
    ]),
    ''
  )
})

test('the rules on sensitive data and generated code are kept', () => {
  assert.equal(
    missing(TEXT, [
      '**Always zero secrets from memory**',
      'Never log secret values',
      'Passphrases must pass strength validation',
      'Always call the wipe helpers from `internal/secutil` after handling derived keys.',
      '**Never manually edit files in `apps/gaia/proto/`**',
      'Name validation is enforced at the gRPC handler level',
      'do not create ad-hoc connections'
    ]),
    ''
  )
})

test('the working sections are there', () => {
  const headings = new Set(TEXT.split('\n').filter((line) => /^#{1,3} /.test(line)))
  const wanted = [
    '## Project Overview',
    '## Repository Layout',
    '## Security rules',
    '## Development Workflows',
    '### Common Make Targets',
    '### Running Tests',
    '### Building',
    '### Protobuf Regeneration',
    '### Go Code Style',
    '### Sensitive Data Handling',
    '### Adding a New CLI Command',
    '### Adding a New TUI Screen',
    '### Test Conventions',
    '## General Guidelines for working with Nx',
    '# context-mode — MANDATORY routing rules'
  ]
  assert.equal(wanted.filter((heading) => !headings.has(heading)).join('\n'), '')
})

test('every docs link is the default host followed by a published path', () => {
  const urls = [...TEXT.matchAll(/https?:\/\/[^\s"'<>()[\]`]+/g)].map((m) => m[0].replace(/[.,;:!]+$/, ''))
  assert.ok(urls.includes(`${HOST}/concepts`), 'no link to the architecture on the site')
  assert.equal(urls.filter((url) => !PUBLISHED.has(url)).join('\n'), '')
})
