import { Footer, Layout, Navbar } from 'nextra-theme-docs'
import { Head } from 'nextra/components'
import { getPageMap } from 'nextra/page-map'
import 'nextra-theme-docs/style.css'

export const metadata = {
  // The site base URL: the docs host resolved by next.config.mjs. Pages declare
  // absolute canonical links against it; the site is served at the host root.
  metadataBase: new URL(process.env.DOCS_SITE_HOST),
  title: {
    default: 'Gaia Docs',
    template: '%s - Gaia Docs'
  },
  description:
    'Reference documentation for Gaia, a self-hosted secrets management daemon.'
}

export default async function RootLayout({ children }) {
  const pageMap = await getPageMap()
  return (
    <html lang="en" dir="ltr" suppressHydrationWarning>
      <Head />
      <body>
        <Layout
          search={null}
          editLink={null}
          feedback={{ content: null }}
          docsRepositoryBase="https://github.com/stain-win/gaia/tree/main/apps/docs/content"
          navbar={<Navbar logo={<b>Gaia</b>} />}
          pageMap={pageMap}
          footer={<Footer>Gaia documentation</Footer>}
        >
          {children}
        </Layout>
      </body>
    </html>
  )
}
