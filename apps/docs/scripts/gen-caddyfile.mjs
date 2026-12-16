// Generate build/Caddyfile from Caddyfile.tmpl (D-02). The template's
// `# {{REDIRECTS}}` marker line is replaced by one `redir ... permanent` line per
// validated redirects.txt entry and one more for its `.md` twin; with no entries
// it is replaced by nothing, so the generated file stays valid Caddy config.
//
// redirects.txt is validated by scripts/lib/redirects.mjs before any of it is
// written: nothing from a request ever reaches a generated Location.
import { mkdir, readFile, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { parseRedirects, redirectDirectives } from './lib/redirects.mjs'

const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const MARKER = /^([ \t]*)#[ \t]*\{\{REDIRECTS\}\}.*\n/m

/**
 * Pure: render the Caddyfile from the template text and the redirects.txt text.
 * Throws, naming each offending line, when redirects.txt has an invalid line.
 */
export function renderCaddyfile(template, redirectsText = '') {
  const marker = MARKER.exec(template)
  if (!marker) {
    throw new Error('Caddyfile.tmpl has no `# {{REDIRECTS}}` marker line')
  }
  const { entries, errors } = parseRedirects(redirectsText)
  if (errors.length > 0) {
    throw new Error(`redirects.txt is invalid:\n  ${errors.join('\n  ')}`)
  }
  const indent = marker[1]
  const block = redirectDirectives(entries)
    .map((directive) => `${indent}${directive}\n`)
    .join('')
  return template.replace(MARKER, () => block)
}

async function readOptional(file) {
  try {
    return await readFile(file, 'utf8')
  } catch (err) {
    if (err.code === 'ENOENT') return ''
    throw err
  }
}

async function main() {
  const template = await readFile(path.join(appDir, 'Caddyfile.tmpl'), 'utf8')
  const redirects = await readOptional(path.join(appDir, 'redirects.txt'))
  const caddyfile = renderCaddyfile(template, redirects)
  const buildDir = path.join(appDir, 'build')
  await mkdir(buildDir, { recursive: true })
  await writeFile(path.join(buildDir, 'Caddyfile'), caddyfile, 'utf8')
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main().catch((err) => {
    console.error(`gen-caddyfile: ${err.message}`)
    process.exit(1)
  })
}
