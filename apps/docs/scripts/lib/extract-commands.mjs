// Command-block extraction for the guide runner (D-10, DOCS-02).
//
// A guide page is also its own test script: every fenced `sh` block is a
// command a reader copies, and the runner (scripts/run-guide.mjs) executes the
// same blocks in an empty sandbox. This module is the pure half: it finds the
// blocks, pairs each with the `text` block that follows it, and checks the
// block-level contract. It does no I/O; the runner owns files, processes and
// the sandbox. Importing it runs nothing.
//
// The block contract (every runnable block is self-contained, so a reader and
// a stateless coding agent get the same result):
//   line 1   cd <dir>                         the working directory, stated
//   line 2   # Requires: <items>              the prerequisites, restated
//   line 3   # step: download key=path ...    optional; the block the runner
//                                             replaces with a built binary
import path from 'node:path'
import { unified } from 'unified'
import remarkParse from 'remark-parse'
import remarkGfm from 'remark-gfm'

const CD_LINE = /^cd \S+$/
const REQUIRES_LINE = /^# Requires: .+$/
const STEP_LINE = /^# step: /
const COMMAND_NAME = /^[a-z][a-z0-9-]*$/
const SPEC_NAME = /^[a-z0-9-]+$/

// Keys a `# step: download` line may carry. `gaia` is the binary the runner
// copies in; `gaia-linux` is the Linux binary a Docker-based guide copies into
// a container image build context; `ansible` is the repository's deploy/ansible
// tree (Plan 12). Beside these fixed keys, `example/<name>` is the reference
// integration in the repository's examples/<name> folder.
// `nextjs-leak` is test material: the browser leak scanner and a copy of the
// Next.js page that leaks the secret on purpose (D-16).
const DOWNLOAD_KEYS = ['gaia', 'gaia-linux', 'ansible', 'nextjs-leak']
const EXAMPLE_KEY = /^example\/[a-z0-9-]+$/

/** Keys that only a page nobody reads may use: what they place must not be copied. */
export const TEST_ONLY_KEYS = ['nextjs-leak']

/**
 * Whether a reader, or an agent, is told to copy commands from this page: a
 * page under content/ or a file of a skill. `file` is relative to apps/docs.
 */
export function isPublishedPage(file) {
  const parts = file.replaceAll('\\', '/').split('/')
  return parts[0] === 'content' || parts.includes('skills') || parts.at(-1) === 'SKILL.md'
}

// Spec keys. Every key of SPEC_KEYS is required; `assets` and `client` are
// optional. `env` is
// where the blocks run: `dir` is an empty sandbox directory on the machine that
// runs the guide; `systemd` is a Debian container booted with systemd (D-18).
const SPEC_KEYS = ['source', 'env', 'after', 'teardown', 'timeout_seconds']
const OPTIONAL_SPEC_KEYS = ['assets', 'client']
/** The languages a spec's `client` may name; lib/client-swap.mjs has one recipe for each. */
export const CLIENT_LANGS = ['go', 'rust', 'js']
export const ENV_VALUES = ['dir', 'systemd']

/**
 * Every fenced `sh` code block of a Markdown page, in source-line order,
 * including blocks nested in list items. `expected` is the value of the
 * `text` block that is the very next sibling of the `sh` block, else
 * undefined. An `.mdx` source is rejected: MDX `Tabs` can hold alternatives
 * that must not both run.
 *
 * @param {string} markdown page source
 * @param {string} file     name used in errors and returned on every block
 * @returns {{file: string, line: number, code: string, expected: string | undefined}[]}
 */
export function runnableBlocks(markdown, file) {
  if (file.endsWith('.mdx')) {
    throw new Error(
      `${file}: an .mdx source cannot be executed; MDX Tabs can hold alternatives that must not both run. Use a .md page.`
    )
  }
  const tree = unified().use(remarkParse).use(remarkGfm).parse(markdown)
  const blocks = []
  const walk = (node) => {
    const children = node.children ?? []
    children.forEach((child, i) => {
      if (child.type === 'code' && child.lang === 'sh') {
        const next = children[i + 1]
        blocks.push({
          file,
          line: child.position.start.line,
          code: child.value,
          expected: next && next.type === 'code' && next.lang === 'text' ? next.value : undefined
        })
      }
      walk(child)
    })
  }
  walk(tree)
  blocks.sort((a, b) => a.line - b.line)
  return blocks
}

/**
 * `# Requires:` line -> what the block needs before it runs. Items are comma
 * separated and trimmed; an item that looks like a bare command name (no dot,
 * no slash) is a command, any other item is a path; the single item `none`
 * means nothing is required; `none` next to another item throws.
 *
 * @param {string} line
 * @returns {{none: boolean, paths: string[], commands: string[]}}
 */
export function parseRequires(line) {
  const body = line.replace(/^# Requires:\s*/, '')
  const items = body
    .split(',')
    .map((s) => s.trim())
    .filter((s) => s !== '')
  if (items.length === 1 && items[0] === 'none') return { none: true, paths: [], commands: [] }
  if (items.includes('none')) {
    throw new Error('`# Requires: none` cannot be combined with other items; list the items or write none alone')
  }
  const commands = []
  const paths = []
  for (const item of items) (COMMAND_NAME.test(item) ? commands : paths).push(item)
  return { none: false, paths, commands }
}

/**
 * `# step: download key=path [key=path]` ->
 * `{ gaia?, 'gaia-linux'?, ansible?, 'nextjs-leak'?, 'example/<name>'? }`. Any other key, a
 * missing `=`, or a line that is not a download step throws.
 *
 * @param {string} line
 * @returns {Record<string, string>}
 */
export function parseDownload(line) {
  const m = /^# step: download(?:\s+(.*))?$/.exec(line)
  if (!m) throw new Error(`not a download step: ${JSON.stringify(line)}`)
  const out = {}
  const pairs = (m[1] ?? '').split(/\s+/).filter((s) => s !== '')
  if (pairs.length === 0) throw new Error('download step names no key=path pair')
  for (const pair of pairs) {
    const eq = pair.indexOf('=')
    const key = eq === -1 ? pair : pair.slice(0, eq)
    const value = eq === -1 ? '' : pair.slice(eq + 1)
    if (!DOWNLOAD_KEYS.includes(key) && !EXAMPLE_KEY.test(key)) {
      const allowed = [...DOWNLOAD_KEYS, 'example/<name>'].join(', ')
      throw new Error(`unknown download key ${JSON.stringify(key)} (allowed: ${allowed})`)
    }
    if (value === '') throw new Error(`download key ${JSON.stringify(key)} has no path`)
    out[key] = value
  }
  return out
}

/**
 * Whether the blocks of `file` must be safe to paste into a shell that does not
 * stop on errors: the integration guides and the skills. `file` is relative to
 * apps/docs.
 */
function isPastedPage(file) {
  return /(^|\/)content\/integrations\/|(^|\/)skills\/[^/]+\/SKILL\.md$/.test(file.replaceAll('\\', '/'))
}

/**
 * A pasted block of several commands must stop at the first one that fails,
 * without closing the reader's shell: after the header lines (and any `export`,
 * which has to outlive the block) it is one subshell, opened by
 * `(set -eu; cd <dir>` and closed by `)`. A secrets file written there is
 * removed by a trap set before it, so a failed import does not leave it behind.
 */
function pasteProblems(where, lines) {
  let start = STEP_LINE.test(lines[2] ?? '') ? 3 : 2
  while (lines[start]?.startsWith('export ')) start++
  const body = lines.slice(start).filter((l) => l.trim() !== '')
  if (body.length < 2) return []

  const errors = []
  const open = `(set -eu; cd ${lines[0].slice('cd '.length)}`
  if (body[0] !== open || body.at(-1) !== ')' || body.slice(1, -1).includes(')')) {
    errors.push(`${where}: a block of several commands must run them between \`${open}\` and \`)\``)
  }
  body.forEach((line, i) => {
    const seed = />\s*(\S*-secrets\.json)\b/.exec(line)?.[1]
    const before = body.slice(0, i)
    // zsh does not run an EXIT trap when a signal ends the subshell.
    if (seed && !(before.includes(`trap 'rm -f ${seed}' EXIT`) && before.includes("trap 'exit 130' INT TERM HUP"))) {
      errors.push(`${where}: set \`trap 'rm -f ${seed}' EXIT\` and \`trap 'exit 130' INT TERM HUP\` before writing ${seed}`)
    }
  })
  return errors
}

/**
 * The block-level contract. Returns a list of `"<file>:<line>: ..."` error
 * strings; an empty list means the block is well formed.
 *
 * @param {{file: string, line: number, code: string}} block
 * @returns {string[]}
 */
export function validateBlock(block) {
  const where = `${block.file}:${block.line}`
  const errors = []
  const lines = block.code.split('\n')
  if (!CD_LINE.test(lines[0] ?? '')) {
    errors.push(`${where}: the first line must be \`cd <dir>\` (every command states its working directory)`)
  }
  if (!REQUIRES_LINE.test(lines[1] ?? '')) {
    errors.push(`${where}: the second line must be \`# Requires: <items>\` (every command restates its prerequisites)`)
  }
  if (REQUIRES_LINE.test(lines[1] ?? '')) {
    try {
      parseRequires(lines[1])
    } catch (err) {
      errors.push(`${where}: ${err.message}`)
    }
  }
  if (STEP_LINE.test(lines[2] ?? '')) {
    try {
      const keys = Object.keys(parseDownload(lines[2]))
      for (const key of keys.filter((k) => TEST_ONLY_KEYS.includes(k) && isPublishedPage(block.file))) {
        errors.push(`${where}: the ${key} download key is for tests; a published page or a skill cannot use it`)
      }
    } catch (err) {
      errors.push(`${where}: ${err.message}`)
    }
  }
  if (isPastedPage(block.file)) errors.push(...pasteProblems(where, lines))
  return errors
}

/**
 * The chain-level rules for one page's blocks (the empty edge): the page must
 * have at least one `sh` block, and the last block must be followed by a
 * non-blank expected `text` block, so a guide always ends on something checked.
 * Returns `"<file>[:<line>]: ..."` strings; an empty list means the chain is
 * runnable.
 *
 * @param {{file: string, line: number, expected: string | undefined}[]} blocks
 * @param {string} file  the page name used in errors
 * @returns {string[]}
 */
export function chainProblems(blocks, file) {
  if (blocks.length === 0) return [`${file}: the source has no sh block to run`]
  const last = blocks[blocks.length - 1]
  if (last.expected === undefined || last.expected.trim() === '') {
    return [`${file}:${last.line}: the last sh block has no expected text block after it`]
  }
  return []
}

/**
 * Check a parsed guide spec (apps/docs/data/guides/<name>.yaml). Returns the
 * spec unchanged; throws naming the spec on the first problem. Unknown keys
 * throw, so a later plan's key must be added here first.
 *
 * @param {unknown} obj  the parsed YAML document
 * @param {string} name  the spec name (the file name without `.yaml`)
 */
export function validateSpec(obj, name) {
  if (!SPEC_NAME.test(name)) throw new Error(`spec ${JSON.stringify(name)}: the name must match ^[a-z0-9-]+$`)
  if (obj === null || typeof obj !== 'object' || Array.isArray(obj)) {
    throw new Error(`spec ${name}: must be a mapping of keys to values`)
  }
  for (const key of Object.keys(obj)) {
    if (!SPEC_KEYS.includes(key) && !OPTIONAL_SPEC_KEYS.includes(key)) {
      const allowed = [...SPEC_KEYS, ...OPTIONAL_SPEC_KEYS].join(', ')
      throw new Error(`spec ${name}: unknown key ${JSON.stringify(key)} (allowed: ${allowed})`)
    }
  }
  for (const key of SPEC_KEYS) {
    if (!(key in obj)) throw new Error(`spec ${name}: missing key ${JSON.stringify(key)}`)
  }
  if (typeof obj.source !== 'string' || obj.source === '') {
    throw new Error(`spec ${name}: source must be a non-empty string (a path relative to apps/docs)`)
  }
  if (!ENV_VALUES.includes(obj.env)) {
    throw new Error(`spec ${name}: env must be one of ${ENV_VALUES.join(', ')}`)
  }
  if (!Array.isArray(obj.after) || obj.after.some((n) => typeof n !== 'string' || !SPEC_NAME.test(n))) {
    throw new Error(`spec ${name}: after must be a list of spec names matching ^[a-z0-9-]+$`)
  }
  if (typeof obj.teardown !== 'string') throw new Error(`spec ${name}: teardown must be a string`)
  if (!Number.isInteger(obj.timeout_seconds) || obj.timeout_seconds <= 0) {
    throw new Error(`spec ${name}: timeout_seconds must be a positive integer`)
  }
  if ('assets' in obj) validateAssets(obj.assets, name)
  if ('client' in obj) validateClient(obj.client, obj.env, name)
  return obj
}

/**
 * `client`: `{ lang, dir }`, the project the page builds with a Gaia client.
 * The runner can swap that client for this repository's libs/ (D-02) and proves
 * which one was built. `dir` is below the sandbox, so `env: dir` only.
 */
function validateClient(client, env, name) {
  const where = `spec ${name}: client`
  if (env !== 'dir') throw new Error(`${where} needs env: dir, the project is built on this machine`)
  if (client === null || typeof client !== 'object' || Array.isArray(client)) {
    throw new Error(`${where} must be a mapping { lang, dir }`)
  }
  const keys = Object.keys(client).sort().join(', ')
  if (keys !== 'dir, lang') throw new Error(`${where} must have exactly the keys lang and dir, found ${keys || 'none'}`)
  if (!CLIENT_LANGS.includes(client.lang)) {
    throw new Error(`${where}.lang must be one of ${CLIENT_LANGS.join(', ')}`)
  }
  const parts = typeof client.dir === 'string' && client.dir.startsWith('~/') ? client.dir.slice(2).split('/') : []
  if (parts.length === 0 || parts.some((part) => part === '' || part === '.' || part === '..')) {
    throw new Error(`${where}.dir must be a directory below ~/, without . or ..`)
  }
}

/**
 * `assets`: a map from a sandbox heredoc target (`~/...` or `/...`) to the
 * repository file the heredoc must equal (a relative path with no `..`).
 */
function validateAssets(assets, name) {
  if (assets === null || typeof assets !== 'object' || Array.isArray(assets)) {
    throw new Error(`spec ${name}: assets must be a mapping from a sandbox target to a repository file`)
  }
  for (const [target, repoPath] of Object.entries(assets)) {
    if (!target.startsWith('~/') && !target.startsWith('/')) {
      throw new Error(`spec ${name}: assets key ${JSON.stringify(target)} must start with ~/ or /`)
    }
    if (
      typeof repoPath !== 'string' ||
      repoPath === '' ||
      repoPath.startsWith('/') ||
      repoPath.split('/').includes('..')
    ) {
      throw new Error(
        `spec ${name}: assets value for ${JSON.stringify(target)} must be a repository-relative path without ..`
      )
    }
  }
}

// The two forms a guide writes a file with. `cat > <target> <<'EOF'` is the plain
// form. `[sudo [-u <user>]] tee <target> [> /dev/null] <<'EOF'` writes a file the
// reader's own account cannot, as root or as a service user. Both need a quoted
// delimiter, so the payload is literal.
const HEREDOC_DELIMITER = String.raw`<<'([A-Za-z_][A-Za-z0-9_]*)'\s*$`
const HEREDOC_LINES = [
  new RegExp(String.raw`^cat\s*>\s*("[^"]+"|'[^']+'|\S+)\s+` + HEREDOC_DELIMITER),
  new RegExp(
    String.raw`^(?:sudo(?:\s+-u\s+\S+)?\s+)?tee\s+("[^"]+"|'[^']+'|[^\s<>]+)(?:\s*>\s*/dev/null)?\s+` + HEREDOC_DELIMITER
  )
]

/** A heredoc target as a sandbox path: `~/...` or absolute, normalised, resolved against the `cd` line. */
function heredocTarget(raw, cdDir) {
  const unquoted = raw.replace(/^["']|["']$/g, '').replace(/^\$\{?HOME\}?(?=\/|$)/, '~')
  const joined = unquoted.startsWith('~') || unquoted.startsWith('/') ? unquoted : `${cdDir}/${unquoted}`
  return path.posix.normalize(joined)
}

/**
 * Every `cat > <target> <<'EOF'` or `[sudo [-u <user>]] tee <target> [> /dev/null]
 * <<'EOF'` heredoc of one block (the quoted-delimiter form
 * only, so the payload is literal). `target` is `~/...` or absolute, resolved
 * against the block's `cd` line; `payload` is byte-exact, including the final
 * newline (an empty heredoc has the empty payload). A heredoc that is never
 * closed throws.
 *
 * @param {{file: string, line: number, code: string}} block
 * @returns {{target: string, payload: string}[]}
 */
export function heredocPayloads(block) {
  const lines = block.code.split('\n')
  const cd = CD_LINE.test(lines[0] ?? '') ? lines[0].slice('cd '.length) : '~'
  const cdDir = cd.replace(/^\$\{?HOME\}?(?=\/|$)/, '~')
  const out = []
  for (let i = 0; i < lines.length; i++) {
    const m = HEREDOC_LINES.map((re) => re.exec(lines[i])).find((hit) => hit !== null)
    if (!m) continue
    const end = lines.indexOf(m[2], i + 1)
    if (end === -1) {
      throw new Error(`${block.file}:${block.line}: the heredoc that writes ${m[1]} is never closed (no line ${m[2]})`)
    }
    const body = lines.slice(i + 1, end)
    out.push({ target: heredocTarget(m[1], cdDir), payload: body.map((l) => `${l}\n`).join('') })
    i = end
  }
  return out
}
