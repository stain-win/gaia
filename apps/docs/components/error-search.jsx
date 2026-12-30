'use client'

// The theme's search box with the matching rows of the error table in front of
// the full-text results (D-15). The theme loads Pagefind itself only while
// `window.pagefind` is unset, so this puts its own object there. That relies on
// undocumented behaviour of nextra 4.6.1; scripts/verify-search.mjs is what
// notices a change. What gets listed is built in scripts/lib/search-results.mjs;
// this file only connects it to the index and to the theme.
import { usePathname } from 'next/navigation'
import { Search } from 'nextra/components'
import { useEffect } from 'react'
import errors from '../generated/errors.json'
import { matchErrors } from '../scripts/lib/error-match.mjs'
import { resultLists } from '../scripts/lib/search-results.mjs'

const LABEL = 'Search documentation'

// Pagefind does not report a file of its index that fails to load: the search
// just finds less, or nothing. So its requests are watched. That only works on
// the page's own thread, which is why its worker is turned off.
let failedRequests = 0
let watching = false

function watchIndexRequests() {
  if (watching) return
  watching = true
  const fetchAsBefore = window.fetch
  window.fetch = async (input, init) => {
    const request = fetchAsBefore.call(window, input, init)
    if (!String(input?.url ?? input).includes('/_pagefind/')) return request
    try {
      const response = await request
      if (!response.ok) failedRequests++
      return response
    } catch (error) {
      failedRequests++
      throw error
    }
  }
}

// One index, one query counter and one second delivery for both boxes the theme
// mounts.
const PAGEFIND = { baseUrl: '/', noWorker: true }
let loading
let reload = false
let latest = 0

// A failed load is forgotten, so that the next query tries again.
const forget = (error) => {
  loading = undefined
  throw error
}

function loadPagefind() {
  // Pagefind keeps a failed start for good, so after a failure the next query
  // reads the index again. Not before: the failed query still uses this one.
  if (reload) {
    reload = false
    loading = loading?.then(async (pagefind) => {
      await pagefind.destroy()
      await pagefind.options(PAGEFIND)
      return pagefind
    }).catch(forget)
  }
  loading ??= import(/* webpackIgnore: true */ '/_pagefind/pagefind.js')
    .then(async (pagefind) => {
      watchIndexRequests()
      await pagefind.options(PAGEFIND)
      return pagefind
    })
    .catch(forget)
  return loading
}

// The index's pages for a query, or null when a newer query replaced it.
async function fullText(query, options) {
  const failedBefore = failedRequests
  try {
    const pagefind = await loadPagefind()
    const response = await pagefind.debouncedSearch(query, options)
    if (!response) return null
    const pages = await Promise.all(response.results.map((result) => result.data()))
    if (failedRequests !== failedBefore) throw new Error('a file of the search index did not load')
    return pages
  } catch (error) {
    reload = true
    throw error
  }
}

// What the theme expects from Pagefind.
const respond = (list) => ({ results: list.map((page) => ({ data: async () => page })) })

// The theme asks once for each query. To give it the full-text results after the
// matching errors, the box is made to ask again: the same text with a word
// joiner, which takes no room, and then the text as the reader had it.
const AGAIN = '\u2060'
let again // { box, query, list, moved }, while the theme is being asked a second time
let waiting // watches a closed panel until it opens

const boxes = () => [...document.querySelectorAll(`input[aria-label="${LABEL}"]`)]
const isOpen = (box) => box.getAttribute('aria-expanded') === 'true'

// Put `text` in a box the way the theme hears typing, keeping the caret.
function type(box, text) {
  const { selectionStart, selectionEnd, selectionDirection } = box
  Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(box, text)
  box.dispatchEvent(new Event('input', { bubbles: true }))
  box.setSelectionRange(selectionStart, selectionEnd, selectionDirection)
}

function stopWaiting() {
  waiting?.disconnect()
  waiting = undefined
}

// How many options below the first the reader's is.
function stepsDown(box) {
  const active = box.getAttribute('aria-activedescendant')
  return Math.max(0, [...document.querySelectorAll('[role=option]')].findIndex((option) => option.id === active))
}

// The theme takes the options away while it asks the index, and the first one is
// active when they are back. Then this goes down again to the reader's: the
// matching errors it was among stay on top. When the options are never taken
// away, the reader's option stays active by itself.
function keepOption(box, query, turn, steps) {
  if (!steps) return
  let gone = false
  const observer = new MutationObserver(() => {
    if (!document.querySelector('[role=option]')) {
      gone = true
      return
    }
    if (!gone) return
    stop()
    if (turn !== latest || box.value !== query || !isOpen(box)) return
    for (let step = 0; step < steps; step++) {
      box.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true, cancelable: true }))
    }
  })
  let timer
  const stop = () => {
    observer.disconnect()
    clearTimeout(timer)
  }
  observer.observe(document.body, { childList: true, subtree: true })
  timer = setTimeout(stop, 2000)
}

function deliverAgain(query, turn, list) {
  stopWaiting()
  const box = boxes().find((el) => el.value === query)
  if (!box || turn !== latest) return
  // Typing opens the panel, and the reader may have closed it.
  if (!isOpen(box)) {
    waiting = new MutationObserver(() => {
      if (isOpen(box)) deliverAgain(query, turn, list)
    })
    waiting.observe(box, { attributeFilter: ['aria-expanded'] })
    return
  }
  again = { box, query, list, moved: stepsDown(box) }
  type(box, query + AGAIN)
}

// Pagefind's debouncedSearch, as the theme calls it: null for a superseded
// query, otherwise results whose data() gives a page and its matching places.
async function debouncedSearch(value, options) {
  if (again) {
    const { box, query, list, moved } = again
    if (value === query + AGAIN) {
      setTimeout(() => {
        if (box.value === value) type(box, query)
      })
      return respond(list)
    }
    again = undefined
    if (value === query) {
      keepOption(box, query, latest, moved)
      return respond(list)
    }
  }

  const turn = ++latest
  stopWaiting()
  const query = value.replaceAll(AGAIN, '')
  const { now, later } = resultLists(query, matchErrors(query, errors), () => fullText(query, options))
  if (now) {
    later.then((list) => {
      if (list && list.length > now.length) deliverAgain(value, turn, list)
    })
    return respond(now)
  }
  const list = await later
  if (!list || turn !== latest) return null
  // A box emptied while the index was busy gets nothing, not the old results.
  return respond(boxes().every((box) => box.value === '') ? [] : list)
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

  // Every empty state is a group of our own, so the theme's `emptyResult` is left
  // only for a blank query, which shows nothing.
  return (
    <Search
      placeholder="Search or paste an error…"
      aria-label={LABEL}
      errorText="Search is unavailable."
      emptyResult={null}
    />
  )
}
