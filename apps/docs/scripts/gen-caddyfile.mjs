// Generate build/Caddyfile from Caddyfile.tmpl (D-02). The template's
// `# {{REDIRECTS}}` marker line is replaced by the redirect rules; with no
// redirects.txt (the redirect parser lands in a later plan) it is replaced by
// nothing, so the generated file stays valid Caddy config.
import { access, mkdir, readFile, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const MARKER = /^[ \t]*#[ \t]*\{\{REDIRECTS\}\}.*\n/m

async function exists(file) {
  try {
    await access(file)
    return true
  } catch {
    return false
  }
}

async function main() {
  const template = await readFile(path.join(appDir, 'Caddyfile.tmpl'), 'utf8')
  if (!MARKER.test(template)) {
    throw new Error('Caddyfile.tmpl has no `# {{REDIRECTS}}` marker line')
  }
  if (await exists(path.join(appDir, 'redirects.txt'))) {
    throw new Error(
      'redirects.txt exists but redirect parsing is not implemented in gen-caddyfile.mjs yet'
    )
  }
  const caddyfile = template.replace(MARKER, '')
  const buildDir = path.join(appDir, 'build')
  await mkdir(buildDir, { recursive: true })
  await writeFile(path.join(buildDir, 'Caddyfile'), caddyfile, 'utf8')
}

main().catch((err) => {
  console.error(`gen-caddyfile: ${err.message}`)
  process.exit(1)
})
