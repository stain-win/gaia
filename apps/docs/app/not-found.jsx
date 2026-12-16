import { NotFoundPage } from 'nextra-theme-docs'
import { useMDXComponents } from '../mdx-components'

// Custom 404 page (UI-SPEC R4). It uses the theme's own heading, paragraph and
// link components, so it adds no stylesheet, class or type scale of its own. The
// issue link is the theme's; it is built from `docsRepositoryBase` in layout.jsx.
export default function NotFound() {
  const { h1: H1, p: P, a: A } = useMDXComponents()
  return (
    <NotFoundPage content="Report a broken link on GitHub" labels="bug">
      <H1>404: Page not found</H1>
      <P>
        There is no page at this URL. Start from the <A href="/reference">reference</A> or the{' '}
        <A href="/llms.txt">agent index</A>.
      </P>
    </NotFoundPage>
  )
}
