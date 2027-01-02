import { Footer, Layout, Navbar } from 'nextra-theme-docs'
import { Head } from 'nextra/components'
import { getPageMap } from 'nextra/page-map'
import 'nextra-theme-docs/style.css'
import './target-row.css' // the site's one custom rule; after the theme's (D-15)
import ErrorSearch from '../components/error-search.jsx'
import { footerText } from '../scripts/lib/stamp.mjs'

// The build stamp (D-17), read at build time. Docker passes an empty value when
// the build arg is not given: use the default. footerText refuses anything that
// is not tag- or hash-shaped, so a bad value fails the build instead of the page.
const stamp = footerText(
  process.env.DOCS_VERSION || 'dev',
  process.env.DOCS_COMMIT || 'unknown'
)

export const metadata = {
  // The site base URL: the docs host resolved by next.config.mjs. Pages declare
  // absolute canonical links against it; the site is served at the host root.
  metadataBase: new URL(process.env.DOCS_SITE_HOST),
  title: {
    default: 'Gaia Docs',
    template: '%s - Gaia Docs'
  },
  // The same sentence as the llms.txt summary (SUMMARY in
  // scripts/build-agent-surface.mjs, UI-SPEC R6); test/site-chrome.test.mjs
  // fails when the two differ. One plain string literal so the test can read it.
  description:
    'Documentation for Gaia, a self-hosted secrets management daemon: a quickstart, concepts, guides for installing and operating it, deployment guides for Docker Compose, systemd and Ansible, integrations for Go, Rust/Actix and Next.js, the consuming-gaia-secrets agent skill and its language skills, CLI commands and flags, gRPC services, configuration keys and environment variables, client library APIs, and troubleshooting for Gaia error messages and gaia doctor checks.'
}

export default async function RootLayout({ children }) {
  const pageMap = await getPageMap()
  return (
    <html lang="en" dir="ltr" suppressHydrationWarning>
      <Head>
        {/* `npm run dev` needs eval and a socket, which the policy forbids. */}
        {process.env.NODE_ENV === 'production' && (
          <meta httpEquiv="Content-Security-Policy" content={process.env.DOCS_CSP} />
        )}
      </Head>
      <body>
        <Layout
          search={<ErrorSearch />}
          editLink={null}
          feedback={{ content: null }}
          docsRepositoryBase="https://github.com/stain-win/gaia/tree/main/apps/docs/content"
          navbar={<Navbar logo={<b>Gaia</b>} />}
          pageMap={pageMap}
          footer={<Footer>{stamp}</Footer>}
          copyPageButton={false}
        >
          {children}
        </Layout>
      </body>
    </html>
  )
}
