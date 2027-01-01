import { generateStaticParamsFor, importPage } from 'nextra/pages'
import { useMDXComponents as getMDXComponents } from '../../mdx-components'

export const generateStaticParams = generateStaticParamsFor('mdxPath')

// Page URL as the site publishes it: `/` joined with the path segments, no
// trailing slash except for the root.
function pageUrl(mdxPath) {
  return '/' + (mdxPath ?? []).join('/')
}

export async function generateMetadata(props) {
  const params = await props.params
  const { metadata } = await importPage(params.mdxPath)
  return {
    ...metadata,
    alternates: { canonical: pageUrl(params.mdxPath) }
  }
}

const Wrapper = getMDXComponents().wrapper

// Nextra's own date is that of another page (scripts/lib/page-dates.mjs).
const pageDates = JSON.parse(process.env.DOCS_PAGE_DATES)

export default async function Page(props) {
  const params = await props.params
  const result = await importPage(params.mdxPath)
  const { default: MDXContent, toc, metadata, sourceCode } = result
  return (
    <Wrapper toc={toc} metadata={{ ...metadata, timestamp: pageDates[metadata.filePath] }} sourceCode={sourceCode}>
      <MDXContent {...props} params={params} />
    </Wrapper>
  )
}
