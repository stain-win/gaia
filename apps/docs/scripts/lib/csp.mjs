// The site's Content-Security-Policy, which Caddyfile.tmpl sends as a header.
// A host that sends no headers of ours (GitHub Pages) leaves it to the pages, so
// app/layout.jsx repeats it in a meta tag. Browsers ignore frame-ancestors there.
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

export function metaPolicy(appDir) {
  const found = /header Content-Security-Policy "([^"]+)"/.exec(readFileSync(join(appDir, 'Caddyfile.tmpl'), 'utf8'))
  if (!found) throw new Error('Caddyfile.tmpl has no Content-Security-Policy')
  return found[1]
    .split(';')
    .map((directive) => directive.trim())
    .filter((directive) => directive && !directive.startsWith('frame-ancestors'))
    .join('; ')
}
