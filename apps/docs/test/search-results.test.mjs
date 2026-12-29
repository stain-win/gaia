import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import { matchErrors } from '../scripts/lib/error-match.mjs'
import { matchGroup, resultLists } from '../scripts/lib/search-results.mjs'

const hit = (id, message = 'daemon is locked') => ({
  id,
  surfaces: ['daemon'],
  message,
  cause: 'The daemon has no master key in memory.',
})
const locked = hit('daemon-locked')

// A page as Pagefind's data() gives it.
const page = (url) => ({ url, meta: { title: url }, sub_results: [{ url, title: url, excerpt: url }] })

const ERRORS_PAGE_FOUND = page('/troubleshooting/errors.html')
const FOUND = [
  page('/contributing/building.html'),
  page('/reference/cli.html'),
  page('/troubleshooting/network.html'),
  ERRORS_PAGE_FOUND,
  page('/'),
  page('/contributing.html'),
  page('/troubleshooting.html'),
  page('/troubleshooting-notes.html'),
]
const urls = (list) => list.map((result) => result.url)
const groupTitles = (list) => list.map((result) => result.meta.title)
const found = (pages) => () => Promise.resolve(pages)

async function full(query, hits, search) {
  const { now, later } = resultLists(query, hits, search)
  return { now, later: await later }
}

test('troubleshooting pages come first, Contributing pages last, the rest in the index order', async () => {
  const { now, later } = await full('word', [], found(FOUND))
  assert.equal(now, null)
  assert.deepEqual(urls(later), [
    '/troubleshooting/network.html',
    '/troubleshooting/errors.html',
    '/troubleshooting.html',
    '/reference/cli.html',
    '/',
    '/troubleshooting-notes.html',
    '/contributing/building.html',
    '/contributing.html',
  ])
})

test('with a match the matching errors lead and the error page is dropped from the rest', async () => {
  const { later } = await full('daemon is locked', [locked], found(FOUND))
  assert.equal(later[0].url, '/troubleshooting/errors#matching-errors')
  assert.equal(later[0].sub_results[0].url, '/troubleshooting/errors#daemon-locked')
  assert.deepEqual(urls(later.slice(1)), [
    '/troubleshooting/network.html',
    '/troubleshooting.html',
    '/reference/cli.html',
    '/',
    '/troubleshooting-notes.html',
    '/contributing/building.html',
    '/contributing.html',
  ])
})

test('one match is "Matching error", two are "Matching errors"', () => {
  assert.equal(matchGroup([locked]).meta?.title, 'Matching error')
  const two = matchGroup([locked, hit('other')])
  assert.equal(two.meta?.title, 'Matching errors')
  assert.ok(two.url.includes('#'), two.url)
  assert.ok(!two.sub_results.some((option) => option.url === two.url))
})

test('a fourth match is not listed, and the order of the matches is kept', () => {
  const group = matchGroup([hit('a'), hit('b'), hit('c'), hit('d')])
  assert.deepEqual(group.sub_results.map((option) => option.title.length > 0 && option.url.split('#')[1]), ['a', 'b', 'c'])
})

test('no match and no page gives the empty state with its one option', async () => {
  const { now, later } = await full('zzzz', [], found([]))
  assert.equal(now, null)
  assert.deepEqual(groupTitles(later), ['No page matches this search'])
  assert.deepEqual(later[0].sub_results, [{
    url: '/troubleshooting/errors#all-errors',
    title: 'Open the error table',
    excerpt: 'Try only the error message, or browse the table.',
  }])
})

test('a match with no page gives only the matching errors', async () => {
  const { later } = await full('daemon is locked', [locked], found([]))
  assert.deepEqual(groupTitles(later), ['Matching error'])
})

const UNAVAILABLE_OPTION = {
  url: '/troubleshooting/errors#all-errors',
  title: 'Open the error table',
  excerpt: 'Full-text search did not load. Reload the page, or browse the table.',
}

test('a search that fails gives the failure state, not the empty state', async () => {
  const { later } = await full('word', [], () => Promise.reject(new Error('import failed')))
  assert.deepEqual(groupTitles(later), ['Search unavailable'])
  assert.deepEqual(later[0].sub_results, [UNAVAILABLE_OPTION])
})

test('a search that throws at once gives the failure state too', async () => {
  const { later } = await full('word', [], () => {
    throw new Error('threw')
  })
  assert.deepEqual(groupTitles(later), ['Search unavailable'])
})

test('the failure state stands below the matching errors', async () => {
  const { later } = await full('daemon is locked', [locked], () => Promise.reject(new Error('no index')))
  assert.deepEqual(groupTitles(later), ['Matching error', 'Search unavailable'])
})

test('nothing in 10 seconds gives the failure state', async () => {
  mock.timers.enable({ apis: ['setTimeout'] })
  try {
    for (const [hits, titles] of [[[], ['Search unavailable']], [[locked], ['Matching error', 'Search unavailable']]]) {
      const { later } = resultLists('daemon is locked', hits, () => new Promise(() => {}))
      let answer
      later.then((list) => { answer = list })
      await new Promise((resolve) => setImmediate(resolve))
      mock.timers.tick(9_999)
      await new Promise((resolve) => setImmediate(resolve))
      assert.equal(answer, undefined, 'answered before 10 seconds')
      mock.timers.tick(1)
      await new Promise((resolve) => setImmediate(resolve))
      assert.deepEqual(answer && groupTitles(answer), titles)
    }
  } finally {
    mock.timers.reset()
  }
})

test('matching errors come at once, and the pages join below the same first option', async () => {
  let release
  const { now, later } = resultLists('daemon is locked', [locked], () => new Promise((resolve) => { release = resolve }))
  assert.deepEqual(groupTitles(now), ['Matching error'])
  await new Promise((resolve) => setImmediate(resolve))
  release(FOUND)
  const list = await later
  assert.deepEqual(list[0], now[0])
  assert.ok(list.length > now.length)
})

test('a superseded search has no answer', async () => {
  for (const hits of [[], [locked]]) {
    const { later } = await full('daemon is locked', hits, found(null))
    assert.equal(later, null)
  }
})

test('excerpts are escaped, and a title stays the text the theme renders as text', async () => {
  const hostile = {
    id: 'x',
    surfaces: ['cli', 'daemon'],
    message: 'cannot read <script>alert("1")</script> & \'more\'',
    cause: '<script>alert("2")</script> & \'more\'',
  }
  const { later } = await full('cannot read', [hostile], found([]))
  const [option] = later[0].sub_results
  // The theme renders a title as a React text node, which escapes it, and an
  // excerpt as HTML. An escaped title would show the entities to the reader.
  assert.equal(option.title, hostile.message)
  assert.equal(
    option.excerpt,
    'Printed by cli, daemon. &lt;script&gt;alert(&quot;2&quot;)&lt;/script&gt; &amp; &#39;more&#39;'
  )
})

test('a query of spaces, box characters and line breaks gives nothing and searches nothing', async () => {
  for (const query of ['', '   ', ' │ ─╭╮ ', '\n\t\r\n', '\u200b\u2060']) {
    let searched = false
    const { now, later } = await full(query, [], () => {
      searched = true
      return Promise.resolve([])
    })
    assert.deepEqual(now, [], JSON.stringify(query))
    assert.equal(later, null)
    assert.equal(searched, false)
  }
})

test('every synthetic option has its own address with a # part', async () => {
  const matching = [locked, hit('b'), hit('c')]
  const lists = [
    (await full('word', matching, () => Promise.reject(new Error('x')))).later,
    (await full('word', [], found([]))).later,
  ]
  assert.deepEqual(lists.map((list) => list.flatMap((group) => group.sub_results).length), [4, 1])
  for (const list of lists) {
    const options = list.flatMap((group) => group.sub_results.map((option) => option.url))
    assert.ok(options.every((url) => url.includes('#')), options.join(' '))
    assert.equal(new Set(options).size, options.length, options.join(' '))
    assert.equal(new Set(urls(list)).size, list.length, urls(list).join(' '))
    assert.ok(urls(list).every((url) => url.includes('#') && !options.includes(url)))
  }
})

test('a query with markup, quotes, emoji and combining characters is compared as text and listed nowhere', async () => {
  const query = '<img src=x onerror=alert(1)> "it\'s" & \u{1F512} cafe\u0301: daemon is locked'
  const hits = matchErrors(query, [locked])
  assert.deepEqual(hits, [locked])
  const { later } = await full(query, hits, found([]))
  assert.deepEqual(later, [matchGroup([locked])])
  for (const piece of ['<img', 'alert', '\u{1F512}', 'cafe']) {
    assert.ok(!JSON.stringify(later).includes(piece), piece)
  }
})
