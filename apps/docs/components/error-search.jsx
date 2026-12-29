'use client'

// The theme's search box with the matching rows of the error table in front of
// the full-text results (D-15). The theme loads Pagefind itself only while
// `window.pagefind` is unset, so this puts its own object there. That relies on
// undocumented behaviour of nextra 4.6.1; scripts/verify-search.mjs is what
// notices a change.
import { usePathname } from 'next/navigation'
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

// The linked row is outlined by `tr:target` (app/target-row.css), and `:target`
// does not follow history.pushState, which the router uses to change pages.
// Only the browser's own navigation to a fragment sets it, so this repeats one
// to the address the page already has. That empties the entry's state, and the
// router ignores Back and Forward to an entry with none: put it back.
// Does nothing when the row is not in the page yet (false) or already matches,
// so a second mounted box running it is harmless.
function retarget() {
  const row = document.getElementById(location.hash.slice(1))
  if (!row) return false
  if (!row.matches(':target')) {
    const state = history.state
    location.replace(location.hash)
    if (state !== null) history.replaceState(state, '')
  }
  return true
}

// The router's state for the page on screen. A fragment navigation the browser
// does by itself (the theme's search, picking a row of the current page; a `#`
// link) makes an entry without it, and Back to that entry from another page
// would change the address but not the page.
let routed

function keepState(event) {
  if (event.state === null && routed?.pathname === location.pathname) {
    history.replaceState(routed.state, '')
  }
}

export default function ErrorSearch() {
  const pathname = usePathname()

  useEffect(() => {
    window.pagefind = { debouncedSearch }
    window.addEventListener('popstate', keepState)
    return () => window.removeEventListener('popstate', keepState)
  }, [])

  // After every page change: keep the page's state and mark the row, waiting
  // for it if the page is not filled yet.
  useEffect(() => {
    if (history.state !== null) routed = { pathname: location.pathname, state: history.state }
    if (!location.hash || retarget()) return
    const observer = new MutationObserver(() => {
      if (retarget()) observer.disconnect()
    })
    observer.observe(document.body, { childList: true, subtree: true })
    return () => observer.disconnect()
  }, [pathname])

  return <Search placeholder="Search or paste an error…" aria-label="Search documentation" />
}
