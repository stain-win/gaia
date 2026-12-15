import { fileURLToPath } from 'node:url'
import nextra from 'nextra'
import { docsHost } from './scripts/lib/pages.mjs'

// The one docs-host value (D-03): resolved once per build from the app
// directory (never the cwd), inlined as DOCS_SITE_HOST, and read by
// app/layout.jsx as metadataBase. A bad DOCS_HOST or a missing
// generated/site.json throws here and fails the build.
const appDir = fileURLToPath(new URL('.', import.meta.url))

const withNextra = nextra({})

export default withNextra({
  output: 'export',
  images: { unoptimized: true },
  env: { DOCS_SITE_HOST: docsHost(appDir) }
})
