// The one page list (D-11) and the one docs-host resolver (D-03).
//
// listPages feeds the `.md` siblings, llms.txt and the content gate;
// docsHost feeds the site base URL (next.config.mjs) and the llms.txt links.
import { access, readdir, readFile } from 'node:fs/promises'
import { readFileSync } from 'node:fs'
import path from 'node:path'
import { pathToFileURL } from 'node:url'
import { parse as parseYaml } from 'yaml'

const PAGE_EXT = /\.(md|mdx)$/
// A bare origin: scheme, host name, optional port. Same shape as the Go side
// (daemon.docsHostPattern) and the Makefile check; no userinfo, query or fragment.
const HOST_PATTERN = /^https?:\/\/[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?(:[0-9]{1,5})?$/

/**
 * The docs host: `DOCS_HOST` when set and non-empty (Docker passes an empty
 * value by default, which must fall back), else generated/site.json's
 * `defaultDocsHost`. Trailing slashes are stripped; anything that is not a bare
 * http(s) origin throws.
 */
export function docsHost(docsDir) {
  const override = process.env.DOCS_HOST
  let host
  let source
  if (override !== undefined && override !== '') {
    host = override
    source = 'DOCS_HOST'
  } else {
    const siteFile = path.join(docsDir, 'generated', 'site.json')
    const site = JSON.parse(readFileSync(siteFile, 'utf8'))
    host = site.defaultDocsHost
    source = 'generated/site.json defaultDocsHost'
  }
  if (typeof host !== 'string') {
    throw new Error(`docs host from ${source} is not a string`)
  }
  host = host.replace(/\/+$/, '')
  if (!HOST_PATTERN.test(host)) {
    throw new Error(
      `docs host from ${source} must be a bare http(s) origin like https://docs.example.com, got ${JSON.stringify(host)}`
    )
  }
  return host
}

async function walk(dir, rel = '') {
  const entries = await readdir(path.join(dir, rel), { withFileTypes: true })
  const files = []
  for (const entry of entries) {
    const next = rel === '' ? entry.name : `${rel}/${entry.name}`
    if (entry.isDirectory()) {
      files.push(...(await walk(dir, next)))
    } else if (PAGE_EXT.test(entry.name) && !entry.name.startsWith('_meta.')) {
      files.push(next)
    }
  }
  return files
}

// file (relative to content/) -> URL. Only the final .md/.mdx extension is
// dropped, so a dotted basename like `a.b.md` keeps its dot.
function fileToUrl(contentRel) {
  const noExt = contentRel.replace(PAGE_EXT, '')
  const segments = noExt.split('/')
  if (segments[segments.length - 1] === 'index') segments.pop()
  return '/' + segments.join('/')
}

function splitFrontmatter(text, file) {
  const normalized = text.replace(/\r\n?/g, '\n')
  const match = /^---\n([\s\S]*?)\n---[ \t]*(?:\n|$)/.exec(normalized)
  if (!match) throw new Error(`${file}: missing frontmatter`)
  return { frontmatter: match[1], body: normalized.slice(match[0].length) }
}

const byteOrder = (a, b) => Buffer.compare(Buffer.from(a), Buffer.from(b))

// The key order of `<dir>/_meta.js` (the same file Nextra reads for the
// sidebar), or [] when the folder has none. Only a `_meta.js` found under
// content/ is ever imported (T-02-34).
async function metaKeys(contentDir, dirRel) {
  const file = path.join(contentDir, dirRel, '_meta.js')
  try {
    await access(file)
  } catch {
    return []
  }
  const mod = await import(pathToFileURL(file).href)
  const meta = mod.default
  if (meta === null || typeof meta !== 'object' || Array.isArray(meta)) {
    throw new Error(`content/${dirRel === '' ? '' : dirRel + '/'}_meta.js: the default export must be an object`)
  }
  return Object.keys(meta)
}

// Navigation order, one rule for the sidebar and llms.txt: depth-first over the
// content tree. In a folder the `index` page comes first, then the `_meta.js`
// keys in their written order, then every remaining entry by URL byte order. A
// name that is both a page and a folder yields the page, then the folder's pages.
async function orderPages(contentDir, byUrl, dirRel = '') {
  const prefix = dirRel === '' ? '' : `${dirRel}/`
  const files = new Set()
  const dirs = new Set()
  for (const entry of await readdir(path.join(contentDir, dirRel), { withFileTypes: true })) {
    if (entry.isDirectory()) dirs.add(entry.name)
    else if (PAGE_EXT.test(entry.name) && !entry.name.startsWith('_meta.')) {
      files.add(entry.name.replace(PAGE_EXT, ''))
    }
  }
  const names = new Set([...files, ...dirs])
  const urlOf = (name) => fileToUrl(prefix + name)
  const order = []
  const place = (name) => {
    if (names.has(name) && !order.includes(name)) order.push(name)
  }
  place('index')
  for (const key of await metaKeys(contentDir, dirRel)) place(key)
  const rest = [...names].filter((name) => !order.includes(name))
  rest.sort((a, b) => byteOrder(urlOf(a), urlOf(b)))
  order.push(...rest)

  const out = []
  for (const name of order) {
    if (files.has(name)) out.push(byUrl.get(urlOf(name)))
    if (dirs.has(name)) out.push(...(await orderPages(contentDir, byUrl, prefix + name)))
  }
  return out
}

/**
 * Walk `<docsDir>/content` and return every page as
 * `{ url, file, title, description, body, mdx }` in navigation order (see
 * orderPages): the order of the sidebar and of llms.txt.
 * `file` is relative to `docsDir`, never absolute.
 */
export async function listPages(docsDir) {
  const contentDir = path.join(docsDir, 'content')
  const rels = await walk(contentDir)
  const pages = []
  const seen = new Map()
  for (const rel of rels) {
    const file = `content/${rel}`
    const { frontmatter, body } = splitFrontmatter(
      await readFile(path.join(contentDir, rel), 'utf8'),
      file
    )
    let meta
    try {
      meta = parseYaml(frontmatter)
    } catch (err) {
      throw new Error(`${file}: invalid frontmatter: ${err.message}`)
    }
    if (meta === null || typeof meta !== 'object') {
      throw new Error(`${file}: frontmatter must be a YAML mapping`)
    }
    const { title, description } = meta
    if (typeof title !== 'string' || title.trim() === '') {
      throw new Error(`${file}: frontmatter is missing a non-empty "title"`)
    }
    if (typeof description !== 'string' || description.trim() === '') {
      throw new Error(`${file}: frontmatter is missing a non-empty "description"`)
    }
    if (description.trim().includes('\n')) {
      throw new Error(`${file}: frontmatter "description" must be a single line`)
    }
    const url = fileToUrl(rel)
    if (seen.has(url)) {
      throw new Error(`${file}: URL ${url} is also produced by ${seen.get(url)}`)
    }
    seen.set(url, file)
    pages.push({
      url,
      file,
      title: title.trim(),
      description: description.trim(),
      body,
      mdx: rel.endsWith('.mdx')
    })
  }
  const ordered = await orderPages(contentDir, new Map(pages.map((page) => [page.url, page])))
  if (ordered.length !== pages.length) {
    throw new Error(`page ordering lost pages: ${pages.length} found, ${ordered.length} ordered`)
  }
  return ordered
}
