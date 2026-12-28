// The published-URL contract (D-05, D-06, D-09).
//
// urls.manifest lists every published URL and is append-only. Rules:
//   1. every manifest URL is a built page, a published raw file (RAW_URLS) or a
//      redirect source;
//   2. every built page and every published raw file is in the manifest;
//   3. every redirect target is a built page (no dangling, chained or looping redirects);
//   4. no redirect source is also a live page.
// Plus: no page under a reserved prefix, the manifest is sorted and unique, and
// (--base <ref>) no line of the manifest at <ref> has been removed.
//
// Usage:
//   node scripts/check-urls.mjs                 check the built tree (exit 1 on any error)
//   node scripts/check-urls.mjs --write         append built pages missing from the manifest
//   node scripts/check-urls.mjs --base <ref>    also fail on a URL removed since <ref>
import { execFile } from 'node:child_process'
import { readFile, readdir, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { promisify } from 'node:util'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { listPages } from './lib/pages.mjs'
import { parseRedirects } from './lib/redirects.mjs'
import { rawUrlOf, SKILLS } from './lib/skills.mjs'

export { parseRedirects }

const run = promisify(execFile)
const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')

// Published URLs that are not pages: raw files the build copies into out/ (D-21,
// D-23): one per listed agent skill. They are held to the manifest exactly like a
// page, so the install URL of a skill cannot move or vanish without an explicit
// redirect.
export const RAW_URLS = SKILLS.map(rawUrlOf)

const URL_LINE = /^\/[a-z0-9._/-]*$/
// Built HTML that is not a published page: the custom 404 and Next's not-found shell.
const NON_PAGE_HTML = new Set(['404.html', '_not-found.html'])
const SAFE_REF = /^[A-Za-z0-9][A-Za-z0-9._/@^~-]*$/

const byteOrder = (a, b) => Buffer.compare(Buffer.from(a), Buffer.from(b))
const htmlFor = (url) => (url === '/' ? 'index.html' : `${url.slice(1)}.html`)

async function readOptional(file) {
  try {
    return await readFile(file, 'utf8')
  } catch (err) {
    if (err.code === 'ENOENT') return undefined
    throw err
  }
}

async function* walk(dir, rel = '') {
  for (const entry of await readdir(path.join(dir, rel), { withFileTypes: true })) {
    const next = rel === '' ? entry.name : `${rel}/${entry.name}`
    if (entry.isDirectory()) yield* walk(dir, next)
    else yield next
  }
}

/**
 * Parse urls.manifest. Returns `{ header, urls: [{ line, url }], errors }`.
 * Comment and blank lines are allowed only before the first URL, so `--write`
 * can rewrite the file without losing anything.
 */
export function parseManifest(text) {
  const header = []
  const urls = []
  const errors = []
  const lines = text.split('\n')
  if (lines[lines.length - 1] === '') lines.pop()
  let seenUrl = false
  lines.forEach((line, index) => {
    const n = index + 1
    if (line === '' || line.startsWith('#')) {
      if (seenUrl) errors.push(`urls.manifest:${n}: comment or blank line after the first URL; keep comments in the header`)
      else header.push(line)
      return
    }
    seenUrl = true
    if (!URL_LINE.test(line) || line.includes('//') || (line.endsWith('/') && line !== '/')) {
      errors.push(`urls.manifest:${n}: ${JSON.stringify(line)} is not a URL path (a "/" path of [a-z0-9._/-], no trailing slash)`)
      return
    }
    urls.push({ line: n, url: line })
  })
  for (let i = 1; i < urls.length; i++) {
    const prev = urls[i - 1].url
    const cur = urls[i].url
    if (prev === cur) errors.push(`urls.manifest:${urls[i].line}: duplicate URL ${cur}`)
    else if (byteOrder(prev, cur) > 0) {
      errors.push(`urls.manifest:${urls[i].line}: ${cur} is out of order after ${prev}; the manifest is sorted byte-wise (npm run urls:update keeps it sorted)`)
    }
  }
  return { header, urls, errors }
}

function parseReserved(text) {
  const prefixes = []
  const errors = []
  text.split('\n').forEach((line, index) => {
    if (line === '' || line.startsWith('#')) return
    if (!/^\/[a-z0-9][a-z0-9._-]*$/.test(line)) {
      errors.push(`reserved-prefixes.txt:${index + 1}: ${JSON.stringify(line)} is not a single-segment prefix like /mcp`)
      return
    }
    prefixes.push(line)
  })
  return { prefixes, errors }
}

// The built page set: listPages cross-checked against the HTML under outDir.
async function builtPages(docsDir, outDir) {
  const errors = []
  const pages = await listPages(docsDir)
  const html = new Set()
  try {
    for await (const rel of walk(outDir)) if (rel.endsWith('.html')) html.add(rel)
  } catch (err) {
    if (err.code === 'ENOENT') throw new Error(`${outDir} does not exist: run npm run build first`)
    throw err
  }
  const urls = new Set(pages.map((p) => p.url))
  for (const page of pages) {
    if (!html.has(htmlFor(page.url))) {
      errors.push(`built: ${page.url} (${page.file}) has no ${htmlFor(page.url)} in the built output`)
    }
  }
  const expected = new Set([...urls].map(htmlFor))
  for (const rel of [...html].sort(byteOrder)) {
    if (!expected.has(rel) && !NON_PAGE_HTML.has(rel)) {
      errors.push(`built: ${rel} is built output that no content file produces`)
    }
  }
  return { pages, errors }
}

function reservedErrors(pages, prefixes) {
  const errors = []
  for (const page of pages) {
    for (const prefix of prefixes) {
      if (page.url === prefix || page.url.startsWith(`${prefix}/`)) {
        errors.push(`reserved: page ${page.url} (${page.file}) is under the reserved prefix ${prefix} (reserved-prefixes.txt)`)
      }
    }
  }
  return errors
}

// Raw files shaped like pages, so the reserved-prefix check treats them alike.
const rawEntries = (rawUrls) => rawUrls.map((url) => ({ url, file: 'RAW_URLS (scripts/check-urls.mjs)' }))

async function git(args, cwd) {
  const { stdout } = await run('git', args, { cwd, encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 })
  return stdout
}

// URLs in urls.manifest at `ref`, or undefined (with a notice) when the file did
// not exist there. Throws when `ref` is not a commit.
async function manifestAt(docsDir, ref, onNotice) {
  if (!SAFE_REF.test(ref)) throw new Error(`base ref ${JSON.stringify(ref)} is not a plain git ref`)
  try {
    await git(['rev-parse', '--verify', '--quiet', `${ref}^{commit}`], docsDir)
  } catch {
    throw new Error(`base ref ${ref} is not a commit in this repository`)
  }
  const prefix = (await git(['rev-parse', '--show-prefix'], docsDir)).trim()
  const spec = `${ref}:${prefix}urls.manifest`
  try {
    await git(['cat-file', '-e', spec], docsDir)
  } catch {
    onNotice(`check-urls: urls.manifest does not exist at ${ref}; nothing to compare against`)
    return undefined
  }
  const { urls } = parseManifest(await git(['show', spec], docsDir))
  return urls.map((u) => u.url)
}

/**
 * Check the URL contract for the docs tree at `docsDir` and the built output at
 * `outDir`. With `base` (a git ref) it also fails on any manifest line removed
 * since that ref. `rawUrls` are the published non-page URLs (RAW_URLS). Returns
 * error strings; empty means the contract holds.
 */
export async function checkUrls({ docsDir, outDir, base, rawUrls = RAW_URLS, onNotice = (m) => console.log(m) }) {
  const errors = []
  const manifestText = await readOptional(path.join(docsDir, 'urls.manifest'))
  if (manifestText === undefined) {
    return ['urls.manifest: missing; create it with npm run urls:update']
  }
  const reservedText = await readOptional(path.join(docsDir, 'reserved-prefixes.txt'))
  if (reservedText === undefined) errors.push('reserved-prefixes.txt: missing')
  const redirectsText = (await readOptional(path.join(docsDir, 'redirects.txt'))) ?? ''

  const manifest = parseManifest(manifestText)
  errors.push(...manifest.errors)
  const reserved = parseReserved(reservedText ?? '')
  errors.push(...reserved.errors)
  const redirects = parseRedirects(redirectsText)
  errors.push(...redirects.errors)

  const built = await builtPages(docsDir, outDir)
  errors.push(...built.errors)
  errors.push(...reservedErrors([...built.pages, ...rawEntries(rawUrls)], reserved.prefixes))

  const pageUrls = new Set(built.pages.map((p) => p.url))
  const rawSet = new Set(rawUrls)
  const manifestUrls = new Set(manifest.urls.map((u) => u.url))
  const sources = new Set(redirects.entries.map((e) => e.from))

  // Rule 1.
  for (const { url } of manifest.urls) {
    if (!pageUrls.has(url) && !rawSet.has(url) && !sources.has(url)) {
      errors.push(
        `rule 1: ${url} is in urls.manifest but is neither a built page, a published raw file nor a redirect source; restore the page or add "${url} <new-url>" to redirects.txt`
      )
    }
  }
  // Rule 2.
  for (const page of built.pages) {
    if (!manifestUrls.has(page.url)) {
      errors.push(`rule 2: built page ${page.url} (${page.file}) is not in urls.manifest; run npm run urls:update`)
    }
  }
  for (const url of rawUrls) {
    if (!manifestUrls.has(url)) {
      errors.push(`rule 2: published raw file ${url} (RAW_URLS in scripts/check-urls.mjs) is not in urls.manifest; run npm run urls:update`)
    }
  }
  // Rules 3 and 4.
  for (const { line, from, to } of redirects.entries) {
    if (!pageUrls.has(to)) {
      const why = sources.has(to)
        ? `${to} is itself a redirect source (chained or looping redirect)`
        : `${to} is not a built page (dangling redirect)`
      errors.push(`rule 3: redirects.txt line ${line}: target ${why}`)
    }
    if (pageUrls.has(from)) {
      errors.push(`rule 4: redirects.txt line ${line}: source ${from} is a live page; remove the redirect or the page`)
    }
  }

  if (base !== undefined) {
    const before = await manifestAt(docsDir, base, onNotice)
    if (before !== undefined) {
      for (const url of before) {
        if (!manifestUrls.has(url)) {
          errors.push(`base: ${url} was in urls.manifest at ${base} and has been removed; the manifest is append-only (D-09), keep the line and add a redirects.txt entry`)
        }
      }
    }
  }
  return errors
}

/**
 * Append built pages missing from urls.manifest, keeping it sorted and never
 * removing a line; published raw files (RAW_URLS) are appended with the pages. Refuses (throws) when the manifest or the built tree is not
 * clean enough to rewrite safely. Returns the URLs added.
 */
export async function writeManifest({ docsDir, outDir, rawUrls = RAW_URLS }) {
  const file = path.join(docsDir, 'urls.manifest')
  const existing = await readOptional(file)
  const manifest = existing === undefined ? { header: [], urls: [], errors: [] } : parseManifest(existing)
  const reservedText = (await readOptional(path.join(docsDir, 'reserved-prefixes.txt'))) ?? ''
  const reserved = parseReserved(reservedText)
  const built = await builtPages(docsDir, outDir)
  const problems = [
    ...manifest.errors,
    ...reserved.errors,
    ...built.errors,
    ...reservedErrors([...built.pages, ...rawEntries(rawUrls)], reserved.prefixes)
  ]
  if (problems.length > 0) throw new Error(`refusing to write urls.manifest:\n  ${problems.join('\n  ')}`)

  const have = new Set(manifest.urls.map((u) => u.url))
  const added = [...built.pages.map((p) => p.url), ...rawUrls].filter((url) => !have.has(url))
  if (added.length === 0) return []
  const all = [...have, ...added].sort(byteOrder)
  const header =
    existing === undefined
      ? [
          '# Published URLs of the Gaia docs site, one per line, sorted byte-wise.',
          '# Append-only (D-09): never delete a line. A page that moves or goes away keeps',
          '# its line here and gains a "<old> <new>" entry in redirects.txt.',
          '# Add a page with: npm run urls:update'
        ]
      : manifest.header
  await writeFile(file, `${[...header, ...all].join('\n')}\n`, 'utf8')
  return added
}

function usage() {
  console.error('usage: node scripts/check-urls.mjs [--write | --base <git-ref>]')
  process.exit(2)
}

async function main() {
  const args = process.argv.slice(2)
  let write = false
  let base
  if (args.length === 1 && args[0] === '--write') write = true
  else if (args.length === 2 && args[0] === '--base' && args[1] !== '' && !args[1].startsWith('-')) base = args[1]
  else if (args.length !== 0) usage()

  const outDir = path.join(appDir, 'out')
  if (write) {
    const added = await writeManifest({ docsDir: appDir, outDir })
    console.log(
      added.length === 0
        ? 'check-urls: urls.manifest already lists every built page'
        : `check-urls: added ${added.length} URL(s) to urls.manifest:\n  ${added.join('\n  ')}`
    )
    return
  }
  const errors = await checkUrls({ docsDir: appDir, outDir, base })
  if (errors.length > 0) {
    for (const error of errors) console.error(`check-urls: ${error}`)
    console.error(`check-urls: ${errors.length} problem(s)`)
    process.exit(1)
  }
  const total = (await listPages(appDir)).length
  console.log(`check-urls: ${total} published URLs match urls.manifest${base ? ` and none was removed since ${base}` : ''}`)
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main().catch((err) => {
    console.error(`check-urls: ${err.message}`)
    process.exit(1)
  })
}
