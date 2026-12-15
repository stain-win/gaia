// Agent surface (D-10, D-11): after `next build`, write a flat `.md` sibling
// for every page and `llms.txt`, both from the one page list.
import { access, mkdir, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { docsHost, listPages } from './lib/pages.mjs'

const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const outDir = path.join(appDir, 'out')

const SUMMARY =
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

// Flat copy: frontmatter already removed by listPages. For `.mdx`, the
// `import ... from 'nextra/components'` lines (the only imports the content
// gate permits) are dropped; they mean nothing outside the site build.
function flatten(page) {
  let body = page.body
  if (page.mdx) {
    body = body.replace(/^import\s.*from\s+['"]nextra\/components['"];?[ \t]*\n/gm, '')
  }
  body = body.replace(/\s+$/, '')
  const text = hasH1(body) ? body : `# ${page.title}\n\n${body}`
  return text.replace(/\s+$/, '') + '\n'
}

const escapeLinkText = (s) => s.replace(/([[\]])/g, '\\$1')

function sectionOf(url) {
  if (url === '/') return 'Overview'
  const first = url.split('/')[1]
  return first.charAt(0).toUpperCase() + first.slice(1)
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

main().catch((err) => {
  console.error(err.message)
  process.exit(1)
})
