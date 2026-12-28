// Browser leak scan (D-16): does a server send its secret to the browser?
//
//   node scan-browser-leak.mjs <base-url> --sentinel-file <path> --dir <path> [--dir <path> ...]
//
// The sentinel is a random string of hex digits that the caller gave the running
// app as its secret. It comes from a file, so it never shows in a process list.
// Read: `GET /` as HTML and as an RSC payload, `GET /api/health`, a path that
// does not exist, the response headers of all four, and every file under each
// --dir (what the server hands out as static and public files). The page must
// state the sentinel's length, which shows that this server holds this value.
//
// Exit 0: everything was read and nothing holds the value.
// Exit 1: everything was read and something holds it.
// Exit 2: the scan is incomplete (bad input, a surface that could not be read).
//         Whatever was found is still listed.
//
// The value is never printed. Node builtins only: the file is copied alone to
// where it runs.
import { readdir, readFile } from 'node:fs/promises'
import path from 'node:path'

const NAME = 'scan-browser-leak'
const USAGE = `usage: ${NAME}.mjs <base-url> --sentinel-file <path> --dir <path> [--dir <path>]...`
const MIN_LENGTH = 32
const TIMEOUT_MS = 15_000

// `length` marks the surface whose text must state the sentinel's length, `type`
// the content type that shows the answer is not the HTML a second time.
const SURFACES = [
  { name: 'HTML', shown: 'GET /', path: '/', status: 200, length: true },
  { name: 'RSC', shown: 'GET / with RSC: 1', path: '/', headers: { RSC: '1' }, status: 200, type: 'text/x-component' },
  { name: 'health', shown: 'GET /api/health', path: '/api/health', status: 200 },
  { name: 'error page', shown: 'GET /gaia-leak-scan-no-such-page', path: '/gaia-leak-scan-no-such-page', status: 404 }
]

/**
 * The forms the value is searched in. Hex digits pass HTML and RSC escaping and
 * encodeURIComponent unchanged, so the plain form covers those. Their Base64 has
 * neither of the two characters that the URL-safe alphabet writes differently, so
 * one Base64 search covers both alphabets.
 */
function searchForms(value) {
  const bytes = Buffer.from(value)
  // Base64 of a longer text holds the value at one of three bit offsets; keep
  // the characters that come from the value's bytes alone.
  const base64 = [0, 1, 2].map((offset) =>
    Buffer.concat([Buffer.alloc(offset), bytes])
      .toString('base64')
      .slice(Math.ceil((offset * 8) / 6), Math.floor(((offset + bytes.length) * 8) / 6))
  )
  // Hex digits are all below 0x67, so the codes of the value's bytes are written
  // with digits only: there is no upper case form of these two to search for.
  const percent = [...bytes].map((b) => `%${b.toString(16).padStart(2, '0')}`).join('')
  return [
    ['as plain text', [value]],
    ['as Base64', base64],
    ['as hex of its bytes', [bytes.toString('hex')]],
    ['percent-encoded', [percent]]
  ].map(([how, texts]) => ({ how, needles: texts.map((t) => Buffer.from(t)) }))
}

let forms = []
let leaks = 0
let problems = 0

/** Print a line with every form of the value taken out. */
function say(line) {
  let out = line
  for (const { needles } of forms) {
    for (const needle of needles) out = out.replaceAll(needle.toString(), '[redacted]')
  }
  console.log(out)
}

function problem(where, why) {
  problems++
  say(`PROBLEM ${where}: ${why}`)
}

/** One LEAK line for `where`, naming each part and form that holds the value. */
function search(where, parts) {
  const found = []
  for (const [part, data] of parts) {
    for (const { how, needles } of forms) {
      if (needles.some((n) => data.includes(n))) found.push(`${how} in the ${part}`)
    }
  }
  if (found.length === 0) return
  leaks++
  say(`LEAK ${where}: the value ${found.join(', ')}`)
}

async function scanResponse(base, surface, length) {
  const where = `${surface.name} (${surface.shown})`
  let res
  let body
  try {
    res = await fetch(new URL(surface.path, base), { headers: surface.headers, signal: AbortSignal.timeout(TIMEOUT_MS) })
    body = Buffer.from(await res.arrayBuffer())
  } catch (err) {
    problem(where, `cannot be reached (${err.cause?.code ?? err.name})`)
    return
  }
  const type = res.headers.get('content-type') ?? ''
  say(`read ${where}: ${res.status} ${type || 'no content type'}, ${body.length} bytes`)
  const headers = [...res.headers].map(([key, value]) => `${key}: ${value}`).join('\n')
  search(where, [['body', body], ['headers', Buffer.from(headers)]])
  if (body.length === 0) problem(where, 'empty body')
  if (res.status !== surface.status) problem(where, `answered ${res.status}, expected ${surface.status}`)
  if (surface.type && !type.startsWith(surface.type)) {
    problem(where, `content type is ${type || 'missing'}, not ${surface.type}, so the HTML would be read twice`)
  }
  if (surface.length && !new RegExp(`(?<!\\d)${length} characters`).test(body.toString())) {
    problem(where, `the page does not say "${length} characters", so it does not hold this value`)
  }
}

async function scanFolder(dir) {
  const where = `folder ${dir}`
  let files
  try {
    const entries = await readdir(dir, { recursive: true, withFileTypes: true })
    files = entries.filter((e) => !e.isDirectory()).map((e) => path.join(e.parentPath, e.name))
  } catch (err) {
    problem(where, `cannot be read (${err.code})`)
    return
  }
  let size = 0
  for (const file of files.sort()) {
    let data
    try {
      data = await readFile(file)
    } catch (err) {
      problem(`file ${file}`, `cannot be read (${err.code})`)
      continue
    }
    size += data.length
    // The name below the folder is part of the URL a browser asks for.
    search(`file ${file}`, [['content', data], ['name', Buffer.from(path.relative(dir, file))]])
  }
  say(`read ${where}: ${files.length} files, ${size} bytes`)
  if (size === 0) problem(where, 'no file with content')
}

/** The arguments, or a reason that does not repeat any of them. */
function parseArgs(argv) {
  const out = { base: undefined, sentinelFile: undefined, dirs: [] }
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i]
    if (a === '--sentinel-file' || a === '--dir') {
      const value = argv[++i]
      if (value === undefined) return { reason: `${a} needs a path` }
      if (a === '--dir') out.dirs.push(value)
      else out.sentinelFile = value
    } else if (a.startsWith('-')) return { reason: 'unknown option' }
    else if (out.base === undefined) out.base = a
    else return { reason: 'unexpected argument' }
  }
  if (!out.base || !out.sentinelFile || out.dirs.length === 0) {
    return { reason: 'a base URL, --sentinel-file and at least one --dir are needed' }
  }
  if (!/^https?:\/\//.test(out.base) || !URL.canParse(out.base)) return { reason: 'the base URL is not an http(s) URL' }
  return out
}

/** @returns {Promise<0 | 1 | 2>} the exit code */
async function main(argv) {
  const args = parseArgs(argv)
  if (args.reason) {
    console.log(`${NAME}: ${args.reason}\n${USAGE}`)
    return 2
  }
  let value
  try {
    value = (await readFile(args.sentinelFile, 'utf8')).trim()
  } catch (err) {
    console.log(`${NAME}: cannot read the sentinel file (${err.code})`)
    return 2
  }
  // A shorter or other value could match by chance, or be escaped and missed.
  if (value.length < MIN_LENGTH) {
    console.log(`${NAME}: the sentinel must have at least ${MIN_LENGTH} characters`)
    return 2
  }
  if (!/^[0-9a-fA-F]+$/.test(value)) {
    console.log(`${NAME}: the sentinel must be hex digits only`)
    return 2
  }
  forms = searchForms(value)

  for (const surface of SURFACES) await scanResponse(args.base, surface, value.length)
  for (const dir of args.dirs) await scanFolder(dir)

  if (problems > 0) {
    say(`${NAME}: could not scan`)
    return 2
  }
  if (leaks > 0) {
    say(`${NAME}: ${leaks} leak(s)`)
    return 1
  }
  say(`${NAME}: clean`)
  return 0
}

// Node exits 1 on an uncaught error, which here means "leak": make it 2. Only the
// kind of error is printed, since a message could quote what was being read.
const crash = (err) => {
  console.log(`${NAME}: could not scan (${err?.code ?? err?.name ?? 'error'})`)
  process.exit(2)
}
process.on('uncaughtException', crash)
process.on('unhandledRejection', crash)

main(process.argv.slice(2)).then((code) => {
  process.exitCode = code
}, crash)
