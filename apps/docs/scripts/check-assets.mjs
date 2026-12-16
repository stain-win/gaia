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

// Whether a browser would resolve `value` to another host. The value is
// resolved the way a browser does it (whitespace stripped, backslashes read as
// slashes, `https:/host` and `//host` forms accepted) against a placeholder
// origin, and anything that lands on a different network host is external.
// Every absolute URL counts, the site's own address included: a page is served
// from wherever it is deployed, so its assets must be relative.
//
// The site may be served over https or plain http (a local run), and a value
// such as `https:/host/x` is same-site on one and another host on the other,
// so it is resolved against both and reported if either leaves the site.
const SITES = ['https://site.invalid', 'http://site.invalid']
const NETWORK_SCHEMES = new Set(['http:', 'https:', 'ws:', 'wss:', 'ftp:'])
function isExternal(value) {
  const raw = value.replace(/[\t\n\r]/g, '').trim()
  if (raw === '') return false
  return SITES.some((site) => {
    let url
    try {
      url = new URL(raw, site + '/')
    } catch {
      return true // unparseable: report it rather than guess
    }
    return NETWORK_SCHEMES.has(url.protocol) && url.origin !== site
  })
}

// HTML character references in an attribute value. Numeric forms are decoded
// in full; named forms are limited to the ones that can spell a URL or a
// quote. (A full HTML parser would cover every name; it is not a declared
// dependency of this package.)
const NAMED = { amp: '&', quot: '"', apos: "'", lt: '<', gt: '>', colon: ':', sol: '/', bsol: '\\', period: '.', Tab: '\t', NewLine: '\n', nbsp: '\u00a0' }
function decodeEntities(text) {
  return text.replace(/&(?:#x([0-9a-f]+)|#([0-9]+)|([a-zA-Z]+));?/gi, (whole, hex, dec, name) => {
    if (hex !== undefined || dec !== undefined) {
      const code = hex !== undefined ? parseInt(hex, 16) : parseInt(dec, 10)
      return code > 0 && code <= 0x10ffff ? String.fromCodePoint(code) : whole
    }
    return Object.hasOwn(NAMED, name) ? NAMED[name] : whole
  })
}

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
    if (!attrs.has(name)) attrs.set(name, decodeEntities(m[2] ?? m[3] ?? m[4] ?? '').trim())
  }
  return attrs
}

// External URLs a CSS text loads: the argument of `url()`, a string inside
// `src()`, the string after `@import`, and every string inside `image-set()`.
// Only `url(` starts a raw url token; `src()` is an ordinary function.
//
// The text is read once, left to right, the way a browser tokenizes it:
// comments are skipped only outside strings, a backslash escape never ends a
// string or a name, and names are compared after their escapes are decoded.
// Reading it with independent regular expressions lets one construct hide
// another (a comment opener inside a string, an escaped quote).
function cssUrls(source) {
  // CSS input preprocessing: CRLF, CR and FF are all one newline.
  const css = source.replace(/\r\n?|\f/g, '\n').replace(/\0/g, '\ufffd')
  const found = []
  const n = css.length
  let i = 0
  const stack = [] // names of the open functions, lower case; '' for a bare paren
  let afterImport = false

  const isHex = (c) => /[0-9a-fA-F]/.test(c)
  const isName = (c) => /[A-Za-z0-9_-]/.test(c) || c > '\u007f'
  const isSpace = (c) => c === ' ' || c === '\t' || c === '\n' || c === '\r' || c === '\f'

  // Reads the escape whose backslash is at i; returns the character it stands for.
  function escape() {
    i++
    if (i >= n) return ''
    if (isHex(css[i])) {
      let hex = ''
      while (i < n && hex.length < 6 && isHex(css[i])) hex += css[i++]
      if (i < n && isSpace(css[i])) i++
      const code = parseInt(hex, 16)
      return code > 0 && code <= 0x10ffff ? String.fromCodePoint(code) : '\ufffd'
    }
    const c = css[i++]
    return c === '\n' || c === '\f' || c === '\r' ? '' : c
  }
  // Reads the string whose opening quote is at i; returns its value.
  function string() {
    const quote = css[i++]
    let value = ''
    while (i < n && css[i] !== quote) {
      if (css[i] === '\\') value += escape()
      else if (css[i] === '\n') break // an unescaped newline ends a bad string
      else value += css[i++]
    }
    if (i < n && css[i] === quote) i++
    return value
  }
  function skipSpace() {
    while (i < n && isSpace(css[i])) i++
  }
  const inImageSet = () => stack.some((name) => name === 'image-set' || name === '-webkit-image-set')

  while (i < n) {
    const c = css[i]
    if (c === '/' && css[i + 1] === '*') {
      const end = css.indexOf('*/', i + 2)
      i = end === -1 ? n : end + 2
      continue
    }
    if (c === '"' || c === "'") {
      const value = string()
      const inner = stack[stack.length - 1]
      if (afterImport || inner === 'src' || (inImageSet() && inner !== 'type')) found.push(value.trim())
      afterImport = false
      continue
    }
    if (c === '@') {
      i++
      let name = ''
      while (i < n && (isName(css[i]) || css[i] === '\\')) name += css[i] === '\\' ? escape() : css[i++]
      afterImport = name.toLowerCase() === 'import'
      continue
    }
    if (isName(c) || c === '\\') {
      let name = ''
      while (i < n && (isName(css[i]) || css[i] === '\\')) name += css[i] === '\\' ? escape() : css[i++]
      if (css[i] !== '(') continue
      i++
      name = name.toLowerCase()
      if (name === 'url') {
        skipSpace()
        afterImport = false
        if (css[i] === '"' || css[i] === "'") {
          // The rest of the function is ordinary tokens (comments, strings,
          // parentheses), so it goes back through the main loop.
          found.push(string().trim())
          stack.push(name)
          continue
        }
        let value = ''
        while (i < n && css[i] !== ')' && !isSpace(css[i])) value += css[i] === '\\' ? escape() : css[i++]
        found.push(value.trim())
        // A url token ends at the next unescaped `)`.
        while (i < n && css[i] !== ')') {
          if (css[i] === '\\') escape()
          else i++
        }
        if (i < n) i++
        continue
      }
      stack.push(name)
      continue
    }
    if (c === '(') stack.push('')
    else if (c === ')') stack.pop()
    else if (c === ';' || c === '{' || c === '}') {
      afterImport = false
      if (c !== ';') stack.length = 0
    }
    i++
  }
  return found.filter(isExternal)
}

// The first URL of each `srcset` / `imagesrcset` candidate.
const srcsetUrls = (value) => value.split(',').map((candidate) => candidate.trim().split(/\s+/)[0] ?? '')

// The URLs one start tag loads, before the external test.
function loadedBy(tag, attrs) {
  const urls = []
  if (SRC_ELEMENTS.has(tag) && attrs.has('src')) urls.push(attrs.get('src'))
  if (attrs.has('srcset') && (tag === 'img' || tag === 'source')) urls.push(...srcsetUrls(attrs.get('srcset')))
  if (tag === 'link' && attrs.has('imagesrcset')) urls.push(...srcsetUrls(attrs.get('imagesrcset')))
  // `ping` posts to its URLs when the link is followed; `background` is the
  // legacy image attribute.
  if ((tag === 'a' || tag === 'area') && attrs.has('ping')) urls.push(...attrs.get('ping').split(/\s+/))
  if (attrs.has('background')) urls.push(attrs.get('background'))
  if (tag === 'meta' && (attrs.get('http-equiv') ?? '').toLowerCase() === 'refresh') {
    const m = /^[^;,]*[;,]\s*(?:url\s*=\s*)?(.*)$/i.exec(attrs.get('content') ?? '')
    if (m) urls.push(m[1].trim().replace(/^(["'])(.*)\1$/, '$2'))
  }
  // `srcdoc` is a whole document: scan it as one.
  if (tag === 'iframe' && attrs.has('srcdoc')) urls.push(...htmlUrls(attrs.get('srcdoc')))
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
  return found.filter(isExternal)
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
