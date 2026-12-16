// Agent surface (D-10, D-11): after `next build`, write a flat `.md` sibling
// for every page and `llms.txt`, both from the one page list.
import { access, mkdir, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { unescapeProse } from './lib/agent-copy.mjs'
import { docsHost, listPages } from './lib/pages.mjs'

const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const outDir = path.join(appDir, 'out')

export const SUMMARY =
  'Reference documentation for Gaia, a self-hosted secrets management daemon: CLI commands, flags and defaults, generated from the source.'

// Page URL -> path relative to out/, without extension. The root is `index`.
const outBase = (url) => (url === '/' ? 'index' : url.slice(1))

function hasH1(body) {
  let fence = null
  for (const line of body.split('\n')) {
    const f = /^ {0,3}(`{3,}|~{3,})/.exec(line)
    if (f) {
      if (fence === null) fence = { ch: f[1][0], len: f[1].length }
      else if (f[1][0] === fence.ch && f[1].length >= fence.len) fence = null
      continue
    }
    if (fence === null && /^# \S/.test(line)) return true
  }
  return false
}

// UI-SPEC R3: the docs theme turns a blockquote that opens with `> [!WARNING]`
// into a warning callout, so the generator writes that opener into the page
// source. The flat copy is read by agents, who must see the marker as text and
// never alert syntax: drop every opener line outside a fenced code block,
// together with the bare `>` line right after it. Fences are tracked the way
// hasH1 does, so verbatim help text inside a fence is never touched. When the
// generator does not write an opener (the R3 fallback) this is a no-op.
function dropAlertOpeners(body) {
  const lines = body.split('\n')
  const kept = []
  let fence = null
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]
    const f = /^ {0,3}(`{3,}|~{3,})/.exec(line)
    if (f) {
      if (fence === null) fence = { ch: f[1][0], len: f[1].length }
      else if (f[1][0] === fence.ch && f[1].length >= fence.len) fence = null
      kept.push(line)
      continue
    }
    if (fence === null && line === '> [!WARNING]') {
      if (lines[i + 1] === '>') i++
      continue
    }
    kept.push(line)
  }
  return kept.join('\n')
}

// Flat copy: frontmatter already removed by listPages. For `.mdx`, the
// `import ... from 'nextra/components'` lines (the only imports the content
// gate permits) are dropped; they mean nothing outside the site build.
// Prose escapes are removed last (see unescapeProse): an agent reads this file
// as text and must see identifiers exactly as it has to type them.
function flatten(page) {
  let body = dropAlertOpeners(page.body)
  if (page.mdx) {
    body = body.replace(/^import\s.*from\s+['"]nextra\/components['"];?[ \t]*\n/gm, '')
  }
  body = unescapeProse(body).replace(/\s+$/, '')
  const text = hasH1(body) ? body : `# ${page.title}\n\n${body}`
  return text.replace(/\s+$/, '') + '\n'
}

const escapeLinkText = (s) => s.replace(/([[\]])/g, '\\$1')

function sectionOf(url) {
  if (url === '/') return 'Overview'
  const first = url.split('/')[1]
  return first.charAt(0).toUpperCase() + first.slice(1)
}

export async function buildAgentSurface() {
  throw new Error('buildAgentSurface: not implemented')
}

async function main() {
  const host = docsHost(appDir)
  const pages = await listPages(appDir)
  if (pages.length === 0) throw new Error('no pages found under content/')

  const missing = []
  for (const page of pages) {
    try {
      await access(path.join(outDir, `${outBase(page.url)}.html`))
    } catch {
      missing.push(`${page.file}: no built page out/${outBase(page.url)}.html`)
    }
  }
  if (missing.length > 0) {
    console.error(missing.join('\n'))
    process.exit(1)
  }

  for (const page of pages) {
    const target = path.join(outDir, `${outBase(page.url)}.md`)
    await mkdir(path.dirname(target), { recursive: true })
    await writeFile(target, flatten(page), 'utf8')
  }

  const sections = new Map()
  for (const page of pages) {
    const name = sectionOf(page.url)
    if (!sections.has(name)) sections.set(name, [])
    sections.get(name).push(page)
  }
  const names = [...sections.keys()].sort((a, b) =>
    a === 'Overview' ? -1 : b === 'Overview' ? 1 : a < b ? -1 : a > b ? 1 : 0
  )
  const lines = ['# Gaia', '', `> ${SUMMARY}`]
  for (const name of names) {
    lines.push('', `## ${name}`, '')
    for (const page of sections.get(name)) {
      lines.push(
        `- [${escapeLinkText(page.title)}](${host}/${outBase(page.url)}.md): ${page.description}`
      )
    }
  }
  await writeFile(path.join(outDir, 'llms.txt'), lines.join('\n') + '\n', 'utf8')
  console.log(`agent surface: ${pages.length} .md siblings and llms.txt (${host})`)
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main().catch((err) => {
    console.error(err.message)
    process.exit(1)
  })
}
