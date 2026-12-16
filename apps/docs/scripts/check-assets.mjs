// No-third-party-assets gate (T-02-22): the built site must not load a script,
// stylesheet, font, image, media file or frame from another host, so reading a
// page never tells a third party who is reading it.
//
// Usage: node scripts/check-assets.mjs [outDir]   (default: ../out)
// Prints `<file>: <url>` per violation and exits 1; exits 1 as well when there
// is nothing to scan, so a wrong directory cannot pass vacuously.
//
// Anchors (`<a href>`) are not loads and are allowed, and so are `<link>`s that
// only describe the page (canonical, alternate, prev, next ...). Nothing here
// allowlists a host: if the theme ever loads one, turn that feature off.
import { readdir, readFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

// A value that points off this site: absolute http(s) or protocol-relative.
const EXTERNAL = /^(?:https?:)?\/\//i

// `<link rel>` values that never make the browser fetch the target.
const NON_LOADING_REL = new Set(['canonical', 'alternate', 'prev', 'next', 'bookmark', 'author', 'license', 'help'])

// Attributes that load their value, per element.
const SRC_ELEMENTS = new Set(['script', 'img', 'iframe', 'source', 'video', 'audio', 'embed', 'track', 'input'])

// One tag: a script or style element with its body (the body is text, not
// markup), or any other start tag whose quoted attribute values may hold `>`.
const TAG = /<(script|style)\b((?:"[^"]*"|'[^']*'|[^>"'])*)>([\s\S]*?)<\/\1\s*>|<([a-zA-Z][\w:-]*)\b((?:"[^"]*"|'[^']*'|[^>"'])*)>/gi
const ATTR = /([^\s"'<>/=]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'>]+)))?/g

function attributes(text) {
  const attrs = new Map()
  for (const m of text.matchAll(ATTR)) {
    const name = m[1].toLowerCase()
    if (!attrs.has(name)) attrs.set(name, (m[2] ?? m[3] ?? m[4] ?? '').trim())
  }
  return attrs
}

// External URLs a CSS text loads: `url(...)` and `@import`.
function cssUrls(css) {
  const found = []
  for (const m of css.matchAll(/url\(\s*(?:"([^"]*)"|'([^']*)'|([^)\s"']*))\s*\)/gi)) {
    found.push((m[1] ?? m[2] ?? m[3] ?? '').trim())
  }
  for (const m of css.matchAll(/@import\s*(?:"([^"]*)"|'([^']*)')/gi)) {
    found.push((m[1] ?? m[2] ?? '').trim())
  }
  return found.filter((url) => EXTERNAL.test(url))
}

// The URLs one start tag loads, before the external test.
function loadedBy(tag, attrs) {
  const urls = []
  if (SRC_ELEMENTS.has(tag) && attrs.has('src')) urls.push(attrs.get('src'))
  if (attrs.has('srcset') && (tag === 'img' || tag === 'source')) {
    for (const candidate of attrs.get('srcset').split(',')) urls.push(candidate.trim().split(/\s+/)[0] ?? '')
  }
  if (tag === 'video' && attrs.has('poster')) urls.push(attrs.get('poster'))
  if (tag === 'object' && attrs.has('data')) urls.push(attrs.get('data'))
  if (tag === 'base' && attrs.has('href')) urls.push(attrs.get('href'))
  if ((tag === 'image' || tag === 'use') && attrs.has('href')) urls.push(attrs.get('href'))
  if ((tag === 'image' || tag === 'use') && attrs.has('xlink:href')) urls.push(attrs.get('xlink:href'))
  if (tag === 'link' && attrs.has('href')) {
    const rel = (attrs.get('rel') ?? '').toLowerCase().split(/\s+/).filter(Boolean)
    const describesOnly = rel.length > 0 && rel.every((token) => NON_LOADING_REL.has(token))
    if (!describesOnly) urls.push(attrs.get('href'))
  }
  if (attrs.has('style')) urls.push(...cssUrls(attrs.get('style')))
  return urls
}

function htmlUrls(html) {
  const found = []
  const markup = html.replace(/<!--[\s\S]*?-->/g, '')
  for (const m of markup.matchAll(TAG)) {
    if (m[1] !== undefined) {
      found.push(...loadedBy(m[1].toLowerCase(), attributes(m[2])))
      if (m[1].toLowerCase() === 'style') found.push(...cssUrls(m[3]))
    } else {
      found.push(...loadedBy(m[4].toLowerCase(), attributes(m[5])))
    }
  }
  return found.filter((url) => EXTERNAL.test(url))
}

async function* walk(dir) {
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name)
    if (entry.isDirectory()) yield* walk(full)
    else yield full
  }
}

/**
 * Scan every `.html` and `.css` file under `outDir`. Returns the external
 * references as `{ file, url }`, `file` relative to `outDir` with `/` separators.
 * Throws when `outDir` holds no `.html` file: there is nothing to vouch for.
 */
export async function checkAssets(outDir) {
  const violations = []
  let html = 0
  for await (const full of walk(outDir)) {
    const ext = path.extname(full).toLowerCase()
    if (ext !== '.html' && ext !== '.css') continue
    if (ext === '.html') html++
    const file = path.relative(outDir, full).split(path.sep).join('/')
    const text = await readFile(full, 'utf8')
    for (const url of ext === '.html' ? htmlUrls(text) : cssUrls(text)) violations.push({ file, url })
  }
  if (html === 0) throw new Error(`no .html files under ${outDir}: nothing to check`)
  return violations
}

async function main() {
  const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
  const outDir = path.resolve(process.argv[2] ?? path.join(appDir, 'out'))
  const violations = await checkAssets(outDir)
  if (violations.length > 0) {
    for (const { file, url } of violations) console.error(`${file}: ${url}`)
    console.error(`check-assets: ${violations.length} reference(s) to another host`)
    process.exit(1)
  }
  console.log('check-assets: no reference to another host in the built HTML and CSS')
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main().catch((err) => {
    console.error(`check-assets: ${err.message}`)
    process.exit(1)
  })
}
