'use client'

// The theme's search box with the matching rows of the error table in front of
// the full-text results (D-15). The theme loads Pagefind itself only while
// `window.pagefind` is unset, so this puts its own object there. That relies on
// undocumented behaviour of nextra 4.6.1; scripts/verify-search.mjs is what
// notices a change.
import { Search } from 'nextra/components'
import { useEffect } from 'react'
import errors from '../generated/errors.json'
import { ERRORS_PAGE, matchErrors, matchGroup } from '../scripts/lib/error-match.mjs'

// One index and one query counter for both boxes the theme mounts.
let loading
let latest = 0

function loadPagefind() {
  loading ??= import(/* webpackIgnore: true */ '/_pagefind/pagefind.js')
    .then(async (pagefind) => {
      await pagefind.options({ baseUrl: '/' })
      return pagefind
    })
    .catch((error) => {
      loading = undefined // try again on the next query
      throw error
    })
  return loading
}

const pageOf = (url) => url.split('#')[0].replace(/\.html$/, '')

// Pagefind's debouncedSearch, as the theme calls it: null for a superseded
// query, otherwise results whose data() gives a page and its matching places.
async function debouncedSearch(query, options) {
  const turn = ++latest
  const hits = matchErrors(query, errors)
  let pages = []
  try {
    const pagefind = await loadPagefind()
    const response = await pagefind.debouncedSearch(query, options)
    if (!response) return null
    pages = await Promise.all(response.results.map((result) => result.data()))
  } catch (error) {
    // The matching errors need no index, so they are still shown.
    console.error('full-text search failed', error)
  }
  if (turn !== latest) return null
  if (hits.length > 0) {
    pages = [matchGroup(hits), ...pages.filter((page) => pageOf(page.url) !== ERRORS_PAGE)]
  }
  return { results: pages.map((page) => ({ data: async () => page })) }
}

export default function ErrorSearch() {
  useEffect(() => {
    window.pagefind = { debouncedSearch }
  }, [])
  return <Search placeholder="Search or paste an error…" aria-label="Search documentation" />
}
