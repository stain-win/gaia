import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import nextra from 'nextra'
import { metaPolicy } from './scripts/lib/csp.mjs'
import { remarkDocsHost } from './scripts/lib/docs-host-rewrite.mjs'
import { pageDates } from './scripts/lib/page-dates.mjs'
import { docsHost } from './scripts/lib/pages.mjs'
import { remarkRowAnchors } from './scripts/lib/row-anchors.mjs'
import { SEARCH_COMPONENT } from './scripts/lib/search-panel-loader.mjs'

// The one docs-host value (D-03): resolved once per build from the app
// directory (never the cwd), inlined as DOCS_SITE_HOST, and read by
// app/layout.jsx as metadataBase. A bad DOCS_HOST or a missing
// generated/site.json throws here and fails the build.
const appDir = fileURLToPath(new URL('.', import.meta.url))
const host = docsHost(appDir)

// The content names the default docs host (D-22); the plugin replaces it with
// this build's host in the HTML pages. build-agent-surface.mjs does the same
// for the `.md` siblings, llms-full.txt and the raw skill.
const defaultHost = JSON.parse(
  readFileSync(new URL('./generated/site.json', import.meta.url), 'utf8')
).defaultDocsHost

const withNextra = nextra({
  mdxOptions: { remarkPlugins: [[remarkDocsHost, { from: defaultHost, to: host }], remarkRowAnchors] }
})

export default withNextra({
  output: 'export',
  // `next dev` would write an AGENTS.md here, which the drift check refuses.
  agentRules: false,
  experimental: { agentUpgrade: false },
  images: { unoptimized: true },
  env: { DOCS_CSP: metaPolicy(appDir), DOCS_SITE_HOST: host, DOCS_PAGE_DATES: JSON.stringify(pageDates(appDir)) },
  webpack(config) {
    const loader = fileURLToPath(new URL('./scripts/lib/search-panel-loader.mjs', import.meta.url))
    config.module.rules.push({ test: SEARCH_COMPONENT, use: loader })
    return config
  }
})
