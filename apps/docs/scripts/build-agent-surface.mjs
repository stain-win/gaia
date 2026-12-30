// Agent surface (D-10, D-11, D-17): after `next build`, write a flat `.md`
// sibling for every page, `llms.txt` and `llms-full.txt`, all from the one
// page list. Importing this module runs nothing; the build runs only when the
// file is the process entry point.
import { access, copyFile, mkdir, readFile, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { unescapeProse } from './lib/agent-copy.mjs'
import { rewriteDefaultHost } from './lib/docs-host-rewrite.mjs'
import { flattenMdx } from './lib/flatten.mjs'
import { rewriteMdLinks } from './lib/md-links.mjs'
import { docsHost, listPages } from './lib/pages.mjs'
import { llmsLineOf, rawUrlOf, SKILLS, skillProblems, sourceOf, versionsOf } from './lib/skills.mjs'
import { checkStamp } from './lib/stamp.mjs'

// The one sentence that says what the docs cover. `app/layout.jsx` reuses it
// as the site's default meta description (UI-SPEC R6), so it lives here only.
export const SUMMARY =
  'Documentation for Gaia, a self-hosted secrets management daemon: a quickstart, concepts, guides for installing and operating it, deployment guides for Docker Compose, systemd and Ansible, integrations for Go, Rust/Actix and Next.js, the consuming-gaia-secrets agent skill and its language skills, CLI commands and flags, gRPC services, configuration keys and environment variables, client library APIs, and troubleshooting for Gaia error messages and gaia doctor checks.'

// Page URL -> path relative to out/, without extension. The root is `index`.
const outBase = (url) => (url === '/' ? 'index' : url.slice(1))

function fenceStep(line, fence) {
  const f = /^ {0,3}(`{3,}|~{3,})/.exec(line)
  if (!f) return { fence, isFence: false }
  if (fence === null) return { fence: { ch: f[1][0], len: f[1].length }, isFence: true }
  if (f[1][0] === fence.ch && f[1].length >= fence.len) return { fence: null, isFence: true }
  return { fence, isFence: true }
}

function hasH1(body) {
  let fence = null
  for (const line of body.split('\n')) {
    const step = fenceStep(line, fence)
    fence = step.fence
    if (step.isFence) continue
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
    const step = fenceStep(line, fence)
    fence = step.fence
    if (step.isFence) {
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

const dropLeadingBlankLines = (text) => text.replace(/^(?:[ \t]*\n)+/, '')
const trimEnd = (text) => text.replace(/\s+$/, '')

// UI-SPEC R2: the flat copy of a page, exactly one H1, then the canonical line.
//
// 1. dropAlertOpeners on the source (before MDX flattening: remark-stringify
//    would escape the opener's bracket and the rule would stop matching);
// 2. `.mdx` only: flattenMdx, which also removes the nextra imports;
// 3. the layout below.
// The caller then removes prose escapes, as the last step.
function layoutPage(page, host) {
  let body = dropAlertOpeners(page.body)
  if (page.mdx) body = flattenMdx(body, page.file)
  body = trimEnd(dropLeadingBlankLines(body))

  const canonical = `> Canonical: ${host}${page.url}`
  const description = page.description

  if (hasH1(body)) {
    const [h1, ...rest] = body.split('\n')
    if (!/^# \S/.test(h1)) {
      throw new Error(`${page.file}: the page H1 must open the body`)
    }
    // A generated page repeats its description as the first paragraph; a page
    // that is only a heading gets the description so the copy is never bare.
    const after = trimEnd(dropLeadingBlankLines(rest.join('\n')))
    return [h1, canonical, after === '' ? description : after].join('\n\n') + '\n'
  }

  const firstParagraph = body.split(/\n[ \t]*\n/, 1)[0].trim()
  const repeats = firstParagraph === description || unescapeProse(firstParagraph) === description
  const parts = [`# ${page.title}`, canonical]
  if (!repeats) parts.push(description)
  if (body !== '') parts.push(body)
  return parts.join('\n\n') + '\n'
}

const escapeLinkText = (s) => s.replace(/([[\]])/g, '\\$1')

function sectionOf(url) {
  if (url === '/') return 'Overview'
  const first = url.split('/')[1]
  return first.charAt(0).toUpperCase() + first.slice(1)
}

// The default docs host the content and the skill are written against
// (generated/site.json). A docs tree without that file has nothing to rewrite.
async function defaultHostOf(docsDir) {
  try {
    return JSON.parse(await readFile(path.join(docsDir, 'generated', 'site.json'), 'utf8')).defaultDocsHost
  } catch (err) {
    if (err.code === 'ENOENT') return undefined
    throw err
  }
}

/**
 * Build `<outDir>/<url>.md` for every page, `llms.txt` and `llms-full.txt`, and
 * write each listed skill (`skills`, default lib/skills.mjs's) from under
 * `skillsRoot` (default the repository root) to its raw URL under `outDir`.
 * `host`, `version` and `commit` are the validated build inputs; nothing else from the environment reaches the output. Every
 * occurrence of the default docs host (`defaultHost`, default
 * generated/site.json's) in the `.md` siblings, llms-full.txt and the raw skills
 * is replaced by `host` (D-22); when they are equal nothing changes.
 */
export async function buildAgentSurface({
  docsDir,
  outDir,
  host,
  version,
  commit,
  skills = SKILLS,
  skillsRoot = path.resolve(docsDir, '..', '..'),
  defaultHost
}) {
  checkStamp('DOCS_VERSION', version)
  checkStamp('DOCS_COMMIT', commit)

  // Each raw file is a committed skill, byte for byte (T-03-35): a missing file,
  // or a skill folder the list does not name, fails the build rather than
  // shipping a site that cannot install it.
  const listProblems = await skillProblems(skillsRoot, skills)
  if (listProblems.length > 0) throw new Error(listProblems.join('\n'))
  const versioned = await Promise.all(
    skills.map(async (skill) => ({ ...skill, ...(await versionsOf(skillsRoot, skill)) }))
  )

  const from = defaultHost ?? (await defaultHostOf(docsDir))
  const rewrite = (text) => rewriteDefaultHost(text, { from, to: host })

  const pages = await listPages(docsDir)
  if (pages.length === 0) throw new Error('no content pages found under content/')

  const missing = []
  for (const page of pages) {
    try {
      await access(path.join(outDir, `${outBase(page.url)}.html`))
    } catch {
      missing.push(`${page.file}: no built page out/${outBase(page.url)}.html`)
    }
  }
  if (missing.length > 0) throw new Error(missing.join('\n'))

  // Order of the final transforms on each page (see layoutPage for the first
  // two): layout, then page links to absolute `.md` URLs (R7, parsed from the
  // still-escaped source, which is what parses reliably), then prose escapes
  // off, then the default host replaced by the build host, last, so the text an
  // agent reads is exactly what is written to the page's `.md` and appended to
  // llms-full.txt.
  const pageUrls = new Set(pages.map((page) => page.url))
  const texts = pages.map((page) =>
    rewrite(unescapeProse(rewriteMdLinks(layoutPage(page, host), { host, pageUrls })))
  )

  for (const [i, page] of pages.entries()) {
    const target = path.join(outDir, `${outBase(page.url)}.md`)
    await mkdir(path.dirname(target), { recursive: true })
    await writeFile(target, texts[i], 'utf8')
  }

  for (const skill of skills) {
    const skillFile = path.join(skillsRoot, sourceOf(skill))
    const rawTarget = path.join(outDir, rawUrlOf(skill).slice(1))
    await mkdir(path.dirname(rawTarget), { recursive: true })
    if (from && from !== host) {
      await writeFile(rawTarget, rewrite(await readFile(skillFile, 'utf8')), 'utf8')
    } else {
      await copyFile(skillFile, rawTarget)
    }
  }

  const buildLine = `Docs build: ${version} (commit ${commit}). Every page is available as markdown at its URL + .md.`

  const sections = new Map()
  for (const page of pages) {
    const name = sectionOf(page.url)
    if (!sections.has(name)) sections.set(name, [])
    sections.get(name).push(page)
  }
  // Sections appear in the order their first page does in the navigation order.
  // The raw skills close the Skills section, which exists even in a tree whose
  // pages do not include one.
  if (!sections.has('Skills')) sections.set('Skills', [])
  const names = [...sections.keys()]
  const lines = ['# Gaia', '', `> ${SUMMARY}`, '', buildLine]
  for (const name of names) {
    lines.push('', `## ${name}`, '')
    for (const page of sections.get(name)) {
      lines.push(
        `- [${escapeLinkText(page.title)}](${host}/${outBase(page.url)}.md): ${page.description}`
      )
    }
    if (name === 'Skills') lines.push(...versioned.map((skill) => llmsLineOf(skill, host)))
  }
  lines.push(
    '',
    '## Optional',
    '',
    `- [Full documentation](${host}/llms-full.txt): every page above as one markdown file, in the same order.`
  )
  await writeFile(path.join(outDir, 'llms.txt'), lines.join('\n') + '\n', 'utf8')

  const header = `# Gaia — full documentation\n\n${buildLine}\n`
  await writeFile(path.join(outDir, 'llms-full.txt'), [header, ...texts].join('\n---\n\n'), 'utf8')

  return { pages: pages.length }
}

async function main() {
  const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
  const host = docsHost(appDir)
  // Docker passes an empty value when the build arg is not given: use the default.
  const version = process.env.DOCS_VERSION || 'dev'
  const commit = process.env.DOCS_COMMIT || 'unknown'
  const { pages } = await buildAgentSurface({
    docsDir: appDir,
    outDir: path.join(appDir, 'out'),
    host,
    version,
    commit
  })
  console.log(
    `agent surface: ${pages} .md siblings, llms.txt and llms-full.txt (${host}, ${version} ${commit})`
  )
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main().catch((err) => {
    console.error(err.message)
    process.exit(1)
  })
}
