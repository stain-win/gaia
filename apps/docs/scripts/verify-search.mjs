// Browser check of the search box and the linked-row highlight against the
// running docs site (D-14, D-15, D-16): the order of the results, the empty and
// failure states, the keys, long text and narrow windows.
//
// Usage: node scripts/verify-search.mjs <http-or-https-origin>
// Prints one `PASS <check>` or `FAIL <check>: <reason>` line per check and a
// final `verify-search: <n> checks, <m> failed`. Exit 0 all passed, 1 any
// failed, 2 bad usage.
//
// CHROME_PATH names the browser; without it the platform's usual Chrome is
// used. Chrome is driven over the DevTools protocol with Node's own WebSocket,
// so the check adds no dependency. It starts its own headless browser with a
// temporary profile and stops only that browser. For an https origin Chrome
// checks the certificate as it does for any site: nothing here turns that off.
//
// The states that need a broken or slow index are made by failing or holding the
// browser's own requests for it, and every case asserts on what is listed: a
// failure of the index raises no event on the page.
//
// Text goes in as a paste event followed by the browser's own text insertion
// (`Input.insertText`), which is what a paste does to an input. The system
// clipboard is never read or written.
import { spawn } from 'node:child_process'
import { existsSync, readFileSync } from 'node:fs'
import { mkdtemp, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'

const PASTED = 'rpc error: code = FailedPrecondition desc = daemon is locked'
const ERRORS_PATH = '/troubleshooting/errors'
const PASTED_TARGET = `${ERRORS_PATH}#daemon-locked`
// A plain word that many pages hold and no error message template matches, so
// only the full-text index can answer it. Without this the check would pass
// with the index broken: the matching error needs no index.
const WORD = 'passphrase'
const ROW = 'daemon-locked'
// The page with an ordinary content link to the error table. No page links a
// row yet, so the check adds the fragment to that link as the page is served.
const LINKING_PAGE = '/troubleshooting'

const COMMAND_DEADLINE_MS = 15_000
const WAIT_DEADLINE_MS = 20_000
const TARGET_DEADLINE_MS = 5_000

// What real programs printed, with the row each of them has to find.
const CAPTURED = JSON.parse(readFileSync(new URL('../test/fixtures/paste-errors.json', import.meta.url), 'utf8'))
const NARROW = [390, 844]
const DESKTOP = [1280, 900]
// Under this a Cause or Fix column breaks its sentences after a word or two.
const COLUMN_MIN = 200

const CHROME_BY_PLATFORM = {
  darwin: '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  linux: '/usr/bin/google-chrome',
  win32: 'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe',
}

let checks = 0
let failed = 0

function record(name, reason) {
  checks++
  if (reason === undefined) {
    console.log(`PASS ${name}`)
  } else {
    failed++
    console.log(`FAIL ${name}: ${reason}`)
  }
}

async function check(name, fn) {
  try {
    record(name, await fn())
  } catch (err) {
    record(name, err.message)
  }
}

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

// The value of `probe()` once it is truthy, or an error naming what was waited
// for, with the last value seen.
async function until(what, probe, deadline = WAIT_DEADLINE_MS) {
  const end = Date.now() + deadline
  let last
  for (;;) {
    last = await probe()
    if (last) return last
    if (Date.now() > end) throw new Error(`gave up after ${deadline / 1000}s waiting for ${what}`)
    await sleep(100)
  }
}

// Start Chrome and resolve with the address of its DevTools socket.
function startChrome(executable, profile) {
  const child = spawn(executable, [
    '--headless=new',
    '--remote-debugging-port=0',
    `--user-data-dir=${profile}`,
    '--no-first-run',
    '--no-default-browser-check',
    '--disable-background-networking',
    '--disable-component-update',
    '--disable-sync',
    '--use-mock-keychain',
    '--password-store=basic',
    '--window-size=1280,900',
    'about:blank',
  ], { stdio: ['ignore', 'ignore', 'pipe'] })
  const endpoint = new Promise((resolve, reject) => {
    let stderr = ''
    const timer = setTimeout(() => reject(new Error('Chrome did not open its DevTools socket in time')), WAIT_DEADLINE_MS)
    child.stderr.on('data', (chunk) => {
      if (stderr === null) return
      stderr += chunk
      const found = /DevTools listening on (ws:\/\/\S+)/.exec(stderr)
      if (!found) return
      stderr = null
      clearTimeout(timer)
      resolve(found[1])
    })
    child.once('error', (err) => {
      clearTimeout(timer)
      reject(err)
    })
    child.once('exit', (code) => {
      clearTimeout(timer)
      reject(new Error(`Chrome exited with code ${code} before it was ready`))
    })
  })
  return { child, endpoint }
}

async function stopChrome(child, cdp) {
  const running = () => child.exitCode === null && child.signalCode === null
  const exited = running() ? new Promise((resolve) => child.once('exit', resolve)) : Promise.resolve()
  cdp?.send('Browser.close').catch(() => {})
  await Promise.race([exited, sleep(5_000)])
  if (running()) {
    child.kill('SIGKILL')
    await Promise.race([exited, sleep(5_000)])
  }
  cdp?.close()
}

async function connect(endpoint) {
  const socket = new WebSocket(endpoint)
  await new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error('the DevTools socket did not open in time')), COMMAND_DEADLINE_MS)
    socket.addEventListener('open', () => { clearTimeout(timer); resolve() }, { once: true })
    socket.addEventListener('error', () => { clearTimeout(timer); reject(new Error('the DevTools socket failed to open')) }, { once: true })
  })
  const pending = new Map()
  const listeners = []
  let id = 0
  socket.addEventListener('message', (event) => {
    const message = JSON.parse(event.data)
    if (message.id === undefined) {
      for (const listener of listeners) listener(message)
      return
    }
    const call = pending.get(message.id)
    if (!call) return
    pending.delete(message.id)
    clearTimeout(call.timer)
    if (message.error) call.reject(new Error(`${call.method}: ${message.error.message}`))
    else call.resolve(message.result)
  })
  return {
    send(method, params = {}, sessionId) {
      return new Promise((resolve, reject) => {
        const call = { method, resolve, reject }
        call.timer = setTimeout(() => {
          pending.delete(call.id)
          reject(new Error(`${method}: no answer within ${COMMAND_DEADLINE_MS / 1000}s`))
        }, COMMAND_DEADLINE_MS)
        call.id = ++id
        pending.set(call.id, call)
        socket.send(JSON.stringify({ id: call.id, method, params, sessionId }))
      })
    },
    on(listener) { listeners.push(listener) },
    close() {
      for (const call of pending.values()) clearTimeout(call.timer)
      pending.clear()
      socket.close()
    },
  }
}

// One page, with every request of the page and of any worker of it recorded, so
// that a file read from somewhere else cannot go unseen.
async function openPage(cdp) {
  const requests = []
  const messages = []
  const watch = async (sessionId) => {
    await cdp.send('Network.enable', {}, sessionId)
    await cdp.send('Runtime.enable', {}, sessionId)
    await cdp.send('Target.setAutoAttach', { autoAttach: true, waitForDebuggerOnStart: true, flatten: true }, sessionId)
  }
  cdp.on(({ method, params, sessionId }) => {
    if (method === 'Network.requestWillBeSent') requests.push(params.request.url)
    if (method === 'Network.webSocketCreated') requests.push(params.url)
    if (method === 'Runtime.consoleAPICalled' && (params.type === 'error' || params.type === 'warning')) {
      messages.push(params.args.map((arg) => arg.value ?? arg.description ?? '').join(' '))
    }
    if (method === 'Runtime.exceptionThrown') messages.push(params.exceptionDetails.exception?.description ?? params.exceptionDetails.text)
    if (method === 'Target.attachedToTarget' && sessionId !== undefined) {
      const child = params.sessionId
      watch(child)
        .catch((err) => messages.push(`cannot watch a ${params.targetInfo.type}: ${err.message}`))
        .finally(() => cdp.send('Runtime.runIfWaitingForDebugger', {}, child).catch(() => {}))
    }
  })
  const { targetId } = await cdp.send('Target.createTarget', { url: 'about:blank' })
  const { sessionId } = await cdp.send('Target.attachToTarget', { targetId, flatten: true })
  await watch(sessionId)

  const evaluate = async (expression) => {
    const { result, exceptionDetails } = await cdp.send('Runtime.evaluate', { expression, returnByValue: true }, sessionId)
    if (exceptionDetails) throw new Error(exceptionDetails.exception?.description ?? exceptionDetails.text)
    return result.value
  }
  return { sessionId, requests, messages, evaluate }
}

// Run `fn` while the document at `url` is served with every link to the error
// page pointing at the row. The link is then rendered, hydrated and followed by
// the site's own code: editing it in the page would not change where the
// router goes.
async function withRowLink(cdp, page, url, fn) {
  let listening = true
  let rewritten = 0
  let failure
  cdp.on(({ method, params, sessionId }) => {
    if (!listening || method !== 'Fetch.requestPaused' || sessionId !== page.sessionId) return
    const { requestId, responseStatusCode, responseHeaders } = params
    const serve = async () => {
      const got = await cdp.send('Fetch.getResponseBody', { requestId }, sessionId)
      const html = Buffer.from(got.body, got.base64Encoded ? 'base64' : 'utf8').toString('utf8')
      // In the markup `href="…"`, in the inlined page data `\\"href\\":\\"…\\"`.
      const body = html.replace(/(href(?:="|\\?":\\?"))\/troubleshooting\/errors(?=\\?")/g, (found) => {
        rewritten++
        return `${found}#${ROW}`
      })
      await cdp.send('Fetch.fulfillRequest', {
        requestId,
        responseCode: responseStatusCode,
        responseHeaders: responseHeaders.filter((h) => !/^content-(encoding|length)$/i.test(h.name)),
        body: Buffer.from(body).toString('base64'),
      }, sessionId)
    }
    serve().catch((err) => {
      failure = err
      cdp.send('Fetch.continueRequest', { requestId }, sessionId).catch(() => {})
    })
  })
  await cdp.send('Fetch.enable', { patterns: [{ urlPattern: url, requestStage: 'Response' }] }, page.sessionId)
  try {
    await visit(page, url)
    if (failure) throw failure
    if (rewritten === 0) throw new Error(`no link to the error page found in the document at ${url}`)
    await fn()
  } finally {
    listening = false
    await cdp.send('Fetch.disable', {}, page.sessionId)
  }
}

const TARGET = `document.querySelector(':target')?.id ?? null`
const HEADING = `document.querySelector('h1')?.innerText ?? null`

// Wait until the row is the element that matches :target.
async function targeted(page) {
  let seen
  await until(`${ROW} to match :target`, async () => {
    seen = await page.evaluate(TARGET)
    return seen === ROW
  }, TARGET_DEADLINE_MS).catch((err) => {
    throw new Error(`${err.message} (:target is ${JSON.stringify(seen)} at ${PASTED_TARGET})`)
  })
}

// A full load sets :target by itself, so a case about a client-side page change
// has to show that there was no full load.
const mark = (page) => page.evaluate('window.sameDocument = true')

async function sameDocument(page) {
  if (!(await page.evaluate('window.sameDocument === true'))) {
    throw new Error('the page was loaded again, so no client-side page change was tested')
  }
}

// Wait until the address and the content both belong to one page. The router
// can change the address and keep the old page on screen.
async function shown(page, what, pathname, heading) {
  await until(`${what} to show ${pathname}`, async () =>
    (await page.evaluate(`location.pathname === ${JSON.stringify(pathname)} && (${HEADING}) === ${JSON.stringify(heading)}`)), TARGET_DEADLINE_MS)
}

async function pickRow(cdp, page) {
  await paste(cdp, page, PASTED)
  await until('the matching error to be listed', async () => (await page.evaluate(OPTIONS))[0]?.href === PASTED_TARGET)
  await pressEnter(cdp, page)
  await until(`the address ${PASTED_TARGET}`, async () =>
    (await page.evaluate('location.pathname + location.hash')) === PASTED_TARGET)
}

// The search box the reader sees: the theme mounts it twice.
const BOX = `[...document.querySelectorAll('input[type=search]')].find((el) => el.offsetParent !== null)`
// A group's title is not an option: it is the nearest element before one.
const OPTIONS = `[...document.querySelectorAll('[role=option]')].map((el) => {
  let title = el.previousElementSibling
  while (title?.getAttribute('role') === 'option') title = title.previousElementSibling
  return {
    href: el.getAttribute('href'),
    text: el.innerText,
    marked: el.querySelector('mark') !== null,
    group: title?.innerText ?? '',
  }
})`

// Load a page and wait until the search box answers with the site's wrapper.
// Text put in before the page is interactive is lost.
async function visit(page, url) {
  await page.evaluate(`location.assign(${JSON.stringify(url)}); true`)
  await until(`the search box on ${url}`, () =>
    page.evaluate(`location.href === ${JSON.stringify(url)} && document.readyState === 'complete' && Boolean(${BOX}) && Boolean(window.pagefind)`).catch(() => false))
}

async function paste(cdp, page, text) {
  const accepted = await page.evaluate(`(() => {
    const box = ${BOX}
    box.focus()
    const data = new DataTransfer()
    data.setData('text/plain', ${JSON.stringify(text)})
    return box.dispatchEvent(new ClipboardEvent('paste', { clipboardData: data, bubbles: true, cancelable: true }))
  })()`)
  if (accepted) await cdp.send('Input.insertText', { text }, page.sessionId)
}

const KEYS = {
  Enter: { code: 'Enter', windowsVirtualKeyCode: 13, text: '\r' },
  Escape: { code: 'Escape', windowsVirtualKeyCode: 27 },
  ArrowDown: { code: 'ArrowDown', windowsVirtualKeyCode: 40 },
  ArrowUp: { code: 'ArrowUp', windowsVirtualKeyCode: 38 },
}

async function press(cdp, page, key) {
  const event = { key, nativeVirtualKeyCode: KEYS[key].windowsVirtualKeyCode, ...KEYS[key] }
  await cdp.send('Input.dispatchKeyEvent', { type: 'keyDown', ...event }, page.sessionId)
  await cdp.send('Input.dispatchKeyEvent', { type: 'keyUp', ...event, text: undefined }, page.sessionId)
}

const pressEnter = (cdp, page) => press(cdp, page, 'Enter')

// What the reader has in front of them: the text in the box, whether its panel
// is shown, and which option is the active one.
const PANEL = `(() => {
  const box = ${BOX}
  const list = document.querySelector('[role=listbox]')
  const options = [...document.querySelectorAll('[role=option]')]
  const active = box && document.getElementById(box.getAttribute('aria-activedescendant'))
  return {
    value: box?.value ?? null,
    shown: Boolean(list) && getComputedStyle(list).visibility !== 'hidden' && list.getBoundingClientRect().height > 0,
    text: list?.innerText ?? '',
    active: active ? options.indexOf(active) : -1,
  }
})()`

const UNAVAILABLE = 'Full-text search did not load. Reload the page, or browse the table.'
const EMPTY_HINT = 'Try only the error message, or browse the table.'
const ALL_ERRORS = `${ERRORS_PATH}#all-errors`
// A query that is an error message and also words that pages hold.
const BOTH = 'daemon is locked'
// Two error messages match this one, and pages hold its words too.
const TWO = 'failed to fetch secrets: daemon is locked'
// Nothing on the site and no error message matches this. Pagefind shortens a word
// it does not know until a prefix matches, so a Latin word finds any page that
// names its first letter as a key. No page uses this script.
const NOTHING = 'ჟღჭ'
const INDEX = '*/_pagefind/*'

// A page load that cannot be satisfied by the page being left.
async function fresh(page, url) {
  await page.evaluate(`location.assign('about:blank'); true`)
  await until('a blank page', () => page.evaluate(`location.href === 'about:blank'`).catch(() => false))
  await visit(page, url)
}

// Run `fn` with every request that matches `pattern` in the hands of
// `onRequest`. The browser cache is off, so that each one is seen.
async function withRequests(cdp, page, pattern, stage, onRequest, fn) {
  let listening = true
  cdp.on(({ method, params, sessionId }) => {
    if (!listening || method !== 'Fetch.requestPaused' || sessionId !== page.sessionId) return
    onRequest(params)
  })
  await cdp.send('Network.setCacheDisabled', { cacheDisabled: true }, page.sessionId)
  await cdp.send('Fetch.enable', { patterns: [{ urlPattern: pattern, requestStage: stage }] }, page.sessionId)
  try {
    await fn()
  } finally {
    listening = false
    await cdp.send('Fetch.disable', {}, page.sessionId)
    await cdp.send('Network.setCacheDisabled', { cacheDisabled: false }, page.sessionId)
    // A file served by the case must not be what a later case gets.
    await cdp.send('Network.clearBrowserCache', {}, page.sessionId)
  }
}

// Requests for the index fail, as if the files were not there.
function withFailing(cdp, page, pattern, fn) {
  let count = 0
  const fail = ({ requestId }) => {
    count++
    cdp.send('Fetch.failRequest', { requestId, errorReason: 'Failed' }, page.sessionId).catch(() => {})
  }
  return withRequests(cdp, page, pattern, 'Request', fail, async () => {
    await fn()
    if (count === 0) throw new Error(`no request matched ${pattern}, so nothing was blocked`)
  })
}

// Requests for the index wait until `release()`.
function withHeld(cdp, page, pattern, fn) {
  const held = []
  let holding = true
  const go = (requestId) => cdp.send('Fetch.continueRequest', { requestId }, page.sessionId).catch(() => {})
  const release = async () => {
    holding = false
    await Promise.all(held.splice(0).map(go))
  }
  const hold = ({ requestId }) => (holding ? held.push(requestId) : go(requestId))
  return withRequests(cdp, page, pattern, 'Request', hold, () => fn(release))
}

// Serve the site's own files with `rewrite` applied to each.
function withRewritten(cdp, page, pattern, rewrite, fn) {
  let failure
  const serve = async ({ requestId, responseStatusCode, responseHeaders }) => {
    const got = await cdp.send('Fetch.getResponseBody', { requestId }, page.sessionId)
    const body = rewrite(Buffer.from(got.body, got.base64Encoded ? 'base64' : 'utf8').toString('utf8'))
    await cdp.send('Fetch.fulfillRequest', {
      requestId,
      responseCode: responseStatusCode,
      responseHeaders: responseHeaders.filter((h) => !/^content-(encoding|length)$/i.test(h.name)),
      body: Buffer.from(body).toString('base64'),
    }, page.sessionId)
  }
  const onRequest = (params) => serve(params).catch((err) => {
    failure = err
    cdp.send('Fetch.continueRequest', { requestId: params.requestId }, page.sessionId).catch(() => {})
  })
  return withRequests(cdp, page, pattern, 'Response', onRequest, async () => {
    await fn()
    if (failure) throw failure
  })
}

const options = (page) => page.evaluate(OPTIONS)
const panel = (page) => page.evaluate(PANEL)
const listed = (page, what, ready) => until(what, async () => {
  const found = await options(page)
  return ready(found) && found
})
const groupsOf = (found) => [...new Set(found.map((o) => o.group.toLowerCase()))]

function expect(what, got, want) {
  if (JSON.stringify(got) !== JSON.stringify(want)) {
    throw new Error(`${what}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`)
  }
}

// The failure state for the text in the box: the groups listed, its one option,
// and the reader's text as it was.
async function unavailable(page, text, groups) {
  const found = await listed(page, 'the failure state', (all) => all.some((o) => o.text.includes(UNAVAILABLE)))
  expect('the groups', groupsOf(found), groups)
  expect('the last option', found.at(-1).href, ALL_ERRORS)
  expect('the text in the box', (await panel(page)).value, text)
}

async function states(cdp, page, base) {
  await check('matching errors are listed at once, and pages join below the active first one', async () => {
    await withHeld(cdp, page, INDEX, async (release) => {
      await fresh(page, `${base}/`)
      await paste(cdp, page, BOTH)
      const first = await listed(page, 'the matching error while the index is held', (all) => all.length > 0)
      expect('the options before the index answers', first.map((o) => o.href), [PASTED_TARGET])
      expect('the active option', (await panel(page)).active, 0)
      await release()
      const all = await listed(page, 'full-text results below it', (found) => found.some((o) => o.marked))
      expect('the first option', all[0].href, PASTED_TARGET)
      expect('the first group', groupsOf(all)[0], 'matching error')
      await until('the text as the reader had it', async () => (await panel(page)).value === BOTH, TARGET_DEADLINE_MS)
      expect('the active option after the results joined', (await panel(page)).active, 0)
      expect('the panel is shown', (await panel(page)).shown, true)
    })
  })

  await check('a panel closed with Escape stays closed, and has every result when it is opened again', async () => {
    await withHeld(cdp, page, INDEX, async (release) => {
      await fresh(page, `${base}/`)
      await paste(cdp, page, BOTH)
      await listed(page, 'the matching error', (all) => all.length > 0)
      await press(cdp, page, 'Escape')
      await until('the panel to close', async () => !(await panel(page)).shown, TARGET_DEADLINE_MS)
      await release()
      await sleep(1_500)
      expect('after the index answered', await panel(page), { value: BOTH, shown: false, text: '', active: -1 })
      await press(cdp, page, 'ArrowDown')
      await listed(page, 'full-text results in the reopened panel', (found) => found.some((o) => o.marked))
    })
  })

  await check('a second match the reader moved to stays active when the pages join', async () => {
    await withHeld(cdp, page, INDEX, async (release) => {
      await fresh(page, `${base}/`)
      await paste(cdp, page, TWO)
      const rows = await listed(page, 'two matching errors', (all) => all.length === 2)
      await press(cdp, page, 'ArrowDown')
      await until('the second option to be active', async () => (await panel(page)).active === 1, TARGET_DEADLINE_MS)
      await release()
      await listed(page, 'full-text results below them', (found) => found.some((o) => o.marked))
      await until('the text as the reader had it', async () => (await panel(page)).value === TWO, TARGET_DEADLINE_MS)
      await sleep(500)
      expect('the active option after the results joined', (await panel(page)).active, 1)
      await pressEnter(cdp, page)
      await until(`the address ${rows[1].href}`, async () =>
        (await page.evaluate('location.pathname + location.hash')) === rows[1].href, TARGET_DEADLINE_MS)
    })
  })

  // A fading panel can stay in the page (scripts/lib/search-panel-loader.mjs).
  await check('the panel opens and closes without a fade', async () => {
    await fresh(page, `${base}/`)
    await page.evaluate(`void new MutationObserver(() => {
      if (document.querySelector('[role=listbox][data-closed], [role=listbox][data-transition]')) window.faded = true
    }).observe(document.body, { subtree: true, childList: true, attributes: true })`)
    await paste(cdp, page, BOTH)
    await listed(page, 'the matching error', (all) => all.length > 0)
    await press(cdp, page, 'Escape')
    await until('the panel to leave the page', () => page.evaluate(`!document.querySelector('[role=listbox]')`), TARGET_DEADLINE_MS)
    expect('whether it faded', await page.evaluate('window.faded === true'), false)
  })

  await check('a match picked before the index answers leaves the box empty', async () => {
    await withHeld(cdp, page, INDEX, async (release) => {
      await fresh(page, `${base}/`)
      await paste(cdp, page, BOTH)
      await listed(page, 'the matching error', (all) => all.length > 0)
      await pressEnter(cdp, page)
      await until(`the address ${PASTED_TARGET}`, async () =>
        (await page.evaluate('location.pathname + location.hash')) === PASTED_TARGET)
      await release()
      await sleep(1_500)
      expect('after the index answered', await panel(page), { value: '', shown: false, text: '', active: -1 })
    })
  })

  await check('troubleshooting pages are listed before other pages', async () => {
    await fresh(page, `${base}/`)
    await paste(cdp, page, 'daemon')
    const found = await listed(page, 'results from several pages', (all) => all.filter((o) => o.marked).length > 3)
    const ranks = found.map((o) => {
      const [path] = o.href.split('#')
      if (/^\/troubleshooting(\/|$)/.test(path)) return 0
      return /^\/contributing(\/|$)/.test(path) ? 2 : 1
    })
    if (!ranks.includes(0) || !ranks.includes(1)) return `the query no longer finds pages of two groups: ${found.map((o) => o.href).join(' ')}`
    expect('the groups of the results in order', ranks, [...ranks].sort())
    return undefined
  })

  await check('a query with no match offers the error table, and Enter opens it', async () => {
    await fresh(page, `${base}/`)
    await paste(cdp, page, NOTHING)
    const found = await listed(page, 'the empty state', (all) => all.some((o) => o.text.includes(EMPTY_HINT)))
    expect('the groups', groupsOf(found), ['no page matches this search'])
    expect('the options', found.map((o) => o.href), [ALL_ERRORS])
    await pressEnter(cdp, page)
    await until(`the address ${ALL_ERRORS}`, async () =>
      (await page.evaluate('location.pathname + location.hash')) === ALL_ERRORS)
  })

  for (const [what, pattern] of [
    ['the chunks of the index', '*/_pagefind/index/*'],
    ['the description of the index', '*/_pagefind/*.pf_meta'],
    ['the result texts', '*/_pagefind/fragment/*'],
    ['every file of the search', INDEX],
  ]) {
    await check(`blocking ${what} gives the failure state, below the matching error`, async () => {
      await withFailing(cdp, page, pattern, async () => {
        await fresh(page, `${base}/`)
        await paste(cdp, page, BOTH)
        await unavailable(page, BOTH, ['matching error', 'search unavailable'])
        expect('the first option', (await options(page))[0].href, PASTED_TARGET)
        await fresh(page, `${base}/`)
        await paste(cdp, page, WORD)
        await unavailable(page, WORD, ['search unavailable'])
      })
    })
  }

  await check('search works again once the index can be read', async () => {
    await fresh(page, `${base}/`)
    await withFailing(cdp, page, '*/_pagefind/index/*', async () => {
      await paste(cdp, page, WORD)
      await unavailable(page, WORD, ['search unavailable'])
    })
    await paste(cdp, page, ' daemon')
    await listed(page, 'full-text results after the failure', (found) => found.some((o) => o.marked))
  })

  await check('an index that never answers gives the failure state after 10 seconds', async () => {
    await withHeld(cdp, page, INDEX, async () => {
      await fresh(page, `${base}/`)
      const start = Date.now()
      await paste(cdp, page, WORD)
      await until('the spinner', async () => (await panel(page)).text.includes('Loading'), TARGET_DEADLINE_MS)
      await unavailable(page, WORD, ['search unavailable'])
      const seconds = (Date.now() - start) / 1000
      if (seconds < 9.5) return `the failure state came after ${seconds}s`
      expect('the spinner is gone', (await panel(page)).text.includes('Loading'), false)
      return undefined
    })
  })

  await check('arrows move, Enter opens the active result, Escape closes and keeps the text', async () => {
    await fresh(page, `${base}/`)
    await paste(cdp, page, WORD)
    const found = await listed(page, 'several results', (all) => all.length > 2 && all.some((o) => o.marked))
    expect('the first option is active', (await panel(page)).active, 0)
    await press(cdp, page, 'ArrowDown')
    await press(cdp, page, 'ArrowDown')
    await press(cdp, page, 'ArrowUp')
    expect('after down, down, up', (await panel(page)).active, 1)
    await press(cdp, page, 'Escape')
    await until('the panel to close', async () => !(await panel(page)).shown, TARGET_DEADLINE_MS)
    expect('the text after Escape', (await panel(page)).value, WORD)
    await press(cdp, page, 'ArrowDown')
    await until('the panel to open', async () => (await panel(page)).shown, TARGET_DEADLINE_MS)
    await until('the first option to be active', async () => (await panel(page)).active === 0, TARGET_DEADLINE_MS)
    await press(cdp, page, 'ArrowDown')
    await pressEnter(cdp, page)
    await until(`the address ${found[1].href}`, async () =>
      (await page.evaluate('location.pathname + location.hash')) === found[1].href, TARGET_DEADLINE_MS)
  })

  await check('a long list scrolls inside the panel and keeps the active result in view', async () => {
    await fresh(page, `${base}/`)
    await paste(cdp, page, 'daemon')
    const found = await listed(page, 'a long list', (all) => all.length > 8 && all.some((o) => o.marked))
    const steps = Math.min(found.length - 1, 20)
    for (let i = 0; i < steps; i++) await press(cdp, page, 'ArrowDown')
    await sleep(300)
    const got = await page.evaluate(`(() => {
      const list = document.querySelector('[role=listbox]')
      const active = document.getElementById((${BOX}).getAttribute('aria-activedescendant'))
      const outer = list.getBoundingClientRect()
      const inner = active.getBoundingClientRect()
      return {
        scrolls: list.scrollHeight > list.clientHeight,
        visible: inner.top >= outer.top - 1 && inner.bottom <= outer.bottom + 1,
        onScreen: outer.bottom <= innerHeight && inner.bottom <= innerHeight,
      }
    })()`)
    expect('the list', got, { scrolls: true, visible: true, onScreen: true })
  })

  await check('an empty box, spaces and box characters open no panel', async () => {
    for (const text of ['   ', ' \u2502 \u2500\u256d\u256e ']) {
      await fresh(page, `${base}/`)
      await paste(cdp, page, text)
      await sleep(1_000)
      expect(`${JSON.stringify(text)}: options`, (await options(page)).length, 0)
      expect(`${JSON.stringify(text)}: the panel is shown`, (await panel(page)).shown, false)
    }
    await fresh(page, `${base}/`)
    await page.evaluate(`(${BOX}).focus(); true`)
    await sleep(500)
    expect('an empty box', await panel(page), { value: '', shown: false, text: '', active: -1 })
  })

  await check('a 2,000 character paste of several lines stays in the one-line box', async () => {
    await fresh(page, `${base}/`)
    const height = await page.evaluate(`(${BOX}).getBoundingClientRect().height`)
    const long = `${'\u2502 lorem ipsum dolor sit amet \u2502\n'.repeat(70)}rpc error: desc = daemon is\nlocked`
    if (long.length < 2_000) return `the pasted text holds ${long.length} characters`
    await paste(cdp, page, long)
    await listed(page, 'the matching error', (all) => all[0]?.href === PASTED_TARGET)
    const got = await page.evaluate(`(() => {
      const box = ${BOX}
      return { height: box.getBoundingClientRect().height, lineBreaks: /[\\r\\n]/.test(box.value) }
    })()`)
    expect('the box', got, { height, lineBreaks: false })
    return undefined
  })
}

async function narrow(cdp, page, base) {
  const size = (width, height) =>
    cdp.send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: false }, page.sessionId)

  try {
    await check('at md width the placeholder ends before the key badge', async () => {
      await size(768, 900)
      await fresh(page, `${base}/`)
      const got = await until('the key badge', () => page.evaluate(`(() => {
        const box = ${BOX}
        const badge = box.parentElement.querySelector('kbd')
        if (getComputedStyle(badge).visibility === 'hidden') return null
        const style = getComputedStyle(box)
        const canvas = document.createElement('canvas').getContext('2d')
        canvas.font = style.fontSize + ' ' + style.fontFamily
        return {
          text: box.getBoundingClientRect().left + parseFloat(style.paddingLeft) + canvas.measureText(box.placeholder).width,
          badge: badge.getBoundingClientRect().left,
          shown: badge.getBoundingClientRect().width > 0,
        }
      })()`))
      if (!got.shown) return 'the key badge is not shown'
      return got.text <= got.badge ? undefined : `the placeholder ends at ${got.text}px, the badge starts at ${got.badge}px`
    })

    // Only one error message is short, so the site is served with a long one, with
    // an unbroken path and markup in it, to see how a result holds it.
    const path = `/var/lib/gaia/${'a'.repeat(120)}`
    const message = `daemon is locked <img src=x onerror=window.pwned=1> while opening ${path}`
    let rewritten = 0
    const rewrite = (script) => script
      .replaceAll('cannot decrypt anything.', 'cannot decrypt anything. <img src=y onerror=window.pwned=2>')
      .replace(/daemon is locked(?=\\?["'])/g, () => {
        rewritten++
        return message
      })

    await check('at phone width a long result title wraps, as text, and the page does not scroll sideways', async () => {
      await size(390, 844)
      await withRewritten(cdp, page, '*/_next/static/*.js', rewrite, async () => {
        await fresh(page, `${base}/`)
        if (rewritten === 0) throw new Error('the error data was not found in the served scripts')
        await page.evaluate(`document.querySelector('button[aria-label="Menu"]').click(); true`)
        await until('the search box in the menu', () => page.evaluate(`Boolean(${BOX})`))
        await paste(cdp, page, `daemon is locked while opening ${path}`)
        await listed(page, 'the long matching error', (all) => all[0]?.href === PASTED_TARGET)
        await sleep(500)
        const got = await page.evaluate(`(() => {
          const option = document.querySelector('[role=option]')
          const [title, excerpt] = option.children
          const list = document.querySelector('[role=listbox]').getBoundingClientRect()
          return {
            title: title.innerText,
            wrapped: title.clientHeight > 3 * parseFloat(getComputedStyle(title).lineHeight),
            clipped: title.scrollWidth > title.clientWidth || getComputedStyle(title).textOverflow === 'ellipsis',
            excerptKeepsMarkupAsText: excerpt.innerText.includes('<img src=y'),
            elements: option.querySelectorAll('img').length,
            ran: window.pwned ?? null,
            sideways: document.documentElement.scrollWidth > innerWidth,
            inside: list.left >= 0 && list.right <= innerWidth,
          }
        })()`)
        expect('the long result', got, {
          title: message,
          wrapped: true,
          clipped: false,
          excerptKeepsMarkupAsText: true,
          elements: 0,
          ran: null,
          sideways: false,
          inside: true,
        })
      })
    })

    await check('the box in the menu gets full-text results below the matching error', async () => {
      await size(390, 844)
      await fresh(page, `${base}/`)
      await page.evaluate(`document.querySelector('button[aria-label="Menu"]').click(); true`)
      await until('the search box in the menu', () => page.evaluate(`Boolean(${BOX})`))
      await paste(cdp, page, BOTH)
      const all = await listed(page, 'full-text results', (found) => found.some((o) => o.marked))
      expect('the first option', all[0].href, PASTED_TARGET)
      await until('the text as the reader had it', async () => (await panel(page)).value === BOTH, TARGET_DEADLINE_MS)
    })
  } finally {
    await cdp.send('Emulation.clearDeviceMetricsOverride', {}, page.sessionId)
  }
}

// D-16: each captured message, pasted into the box, one line for each.
async function captured(cdp, page, base) {
  for (const [index, fixture] of CAPTURED.entries()) {
    const { program, situation, version } = fixture.source
    const name = `capture ${index + 1} of ${CAPTURED.length}, ${program} ${situation} (${version})`
    try {
      await fresh(page, `${base}/`)
      await paste(cdp, page, fixture.text)
      const [first] = await listed(page, 'any result', (all) => all.length > 0)
      const [where, id] = first.href.split('#')
      const found = where === ERRORS_PATH ? id : first.href
      record(`${name} finds ${found}`, found === fixture.id ? undefined : `want ${fixture.id}`)
    } catch (err) {
      record(name, err.message)
    }
  }
}

// The rows of the error table in the order shown, each with its own background
// and height while no row is linked.
const ROWS = `[...document.querySelectorAll('article table tbody tr')].map((row) => ({
  id: row.id,
  background: getComputedStyle(row).backgroundColor,
  height: row.getBoundingClientRect().height,
}))`

// What the linked row looks like, and where it is. The outline is drawn around
// the row's own box, so that box has to hold every cell.
const LINKED = `(() => {
  const row = document.querySelector(':target')
  if (!row) return null
  const style = getComputedStyle(row)
  const box = row.getBoundingClientRect()
  const cells = [...row.children].map((cell) => cell.getBoundingClientRect())
  const off = Math.max(
    Math.abs(box.left - Math.min(...cells.map((cell) => cell.left))),
    Math.abs(box.right - Math.max(...cells.map((cell) => cell.right))),
    Math.abs(box.top - Math.min(...cells.map((cell) => cell.top))),
    Math.abs(box.bottom - Math.max(...cells.map((cell) => cell.bottom))),
  )
  return {
    id: row.id,
    outline: style.outlineStyle + ' ' + style.outlineWidth,
    background: style.backgroundColor,
    aroundEveryCell: off <= 1,
    inView: box.top >= 0 && box.top < innerHeight,
    width: Math.round(box.width),
  }
})()`

// The element around the error table that scrolls sideways, and the page.
const SCROLLING = `(() => {
  let box = document.querySelector('article table')
  while (box && !(box.scrollWidth > box.clientWidth && /auto|scroll/.test(getComputedStyle(box).overflowX))) {
    box = box.parentElement
  }
  return {
    pageScrolls: document.documentElement.scrollWidth > innerWidth,
    boxScrolls: Boolean(box) && box !== document.documentElement && box !== document.body,
  }
})()`

async function linked(cdp, page, base, id) {
  await fresh(page, `${base}${ERRORS_PATH}#${id}`)
  return until(`the row ${id} to be linked and in view`, async () => {
    const got = await page.evaluate(LINKED)
    return got?.id === id && got.inView && got
  }, TARGET_DEADLINE_MS)
}

// The linked row (UI-SPEC, Linked Row Highlight) and the width of the table.
async function table(cdp, page, base) {
  const size = ([width, height]) =>
    cdp.send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: false }, page.sessionId)
  const scheme = (value) =>
    cdp.send('Emulation.setEmulatedMedia', { features: [{ name: 'prefers-color-scheme', value }] }, page.sessionId)
  const errorTable = async () => {
    await fresh(page, `${base}${ERRORS_PATH}`)
    return page.evaluate(ROWS)
  }

  try {
    await size(DESKTOP)
    for (const theme of ['light', 'dark']) {
      await check(`the first, a striped and the last row are outlined from a direct load, in ${theme}`, async () => {
        await scheme(theme)
        const rows = await errorTable()
        expect('the dark theme is on', await page.evaluate(`document.documentElement.classList.contains('dark')`), theme === 'dark')
        const [first, striped, last] = [rows[0], rows[1], rows.at(-1)]
        if (first.background === striped.background) return 'the second row is not striped, so no striped row is tested'
        const seen = []
        for (const row of [first, striped, last]) seen.push(await linked(cdp, page, base, row.id))
        expect('the outlines', seen.map((got) => got.outline), Array(3).fill('solid 2px'))
        expect('the outline is around every cell', seen.map((got) => got.aroundEveryCell), Array(3).fill(true))
        expect('one background for all three', new Set(seen.map((got) => got.background)).size, 1)
        if (seen[0].background === first.background) return 'the linked first row has the background of an unlinked one'
        return undefined
      })
    }
    await scheme('light')

    await check('the tallest row, which wraps, is outlined around all of its lines', async () => {
      const rows = await errorTable()
      const tallest = rows.reduce((a, b) => (b.height > a.height ? b : a))
      if (tallest.height < 3 * Math.min(...rows.map((row) => row.height)) / 2) return 'no row of the table wraps'
      const got = await linked(cdp, page, base, tallest.id)
      expect(tallest.id, [got.outline, got.aroundEveryCell], ['solid 2px', true])
      return undefined
    })

    await check(`at ${DESKTOP[0]}px the longest message leaves Cause and Fix ${COLUMN_MIN}px each`, async () => {
      await errorTable()
      const columns = await page.evaluate(`Object.fromEntries([...document.querySelectorAll('article table thead th')]
        .map((cell) => [cell.innerText.trim().toLowerCase(), Math.round(cell.getBoundingClientRect().width)]))`)
      console.log(`  columns at ${DESKTOP[0]}px: ${JSON.stringify(columns)}`)
      const narrow = ['cause', 'fix'].filter((name) => !(columns[name] >= COLUMN_MIN))
      return narrow.length === 0 ? undefined : `the columns are ${JSON.stringify(columns)}`
    })

    await check(`at ${NARROW[0]}px the table scrolls in its own box and the page does not`, async () => {
      await size(NARROW)
      await errorTable()
      expect('what scrolls sideways', await page.evaluate(SCROLLING), { pageScrolls: false, boxScrolls: true })
      return undefined
    })

    await check(`at ${NARROW[0]}px the outline stays as wide as the row after the table was scrolled sideways`, async () => {
      await size(NARROW)
      const rows = await errorTable()
      const before = await linked(cdp, page, base, rows[1].id)
      const scrolled = await page.evaluate(`(() => {
        let box = document.querySelector('article table')
        while (box && !(box.scrollWidth > box.clientWidth)) box = box.parentElement
        box.scrollLeft = box.scrollWidth
        return box.scrollLeft
      })()`)
      if (!(scrolled > 0)) return 'the table did not scroll sideways'
      const after = await page.evaluate(LINKED)
      expect('the row after scrolling', [after.outline, after.aroundEveryCell, after.width], ['solid 2px', true, before.width])
      if (!(after.width > NARROW[0])) return `the row is ${after.width}px wide, no wider than the screen`
      return undefined
    })
  } finally {
    await cdp.send('Emulation.clearDeviceMetricsOverride', {}, page.sessionId)
    await cdp.send('Emulation.setEmulatedMedia', { features: [] }, page.sessionId)
  }
}

async function run(cdp, base) {
  const page = await openPage(cdp)
  const host = new URL(base).host

  // A site that cannot be loaded, say for its certificate, would fail every
  // check slowly and for the same reason.
  const { errorText } = await cdp.send('Page.navigate', { url: `${base}/` }, page.sessionId)
  record(`the site loads from ${base}`, errorText)
  if (errorText) return

  await check('the search box has its placeholder and accessible name', async () => {
    await visit(page, `${base}/`)
    const got = await page.evaluate(`[(${BOX}).placeholder, (${BOX}).getAttribute('aria-label')]`)
    const want = ['Search or paste an error', 'Search documentation']
    return JSON.stringify(got) === JSON.stringify(want) ? undefined : `got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`
  })

  // D-16: what a reader really pastes carries paths, names and text around the
  // message.
  await check('pasted terminal output with file paths and names lists the row first', async () => {
    await visit(page, `${base}/`)
    await paste(cdp, page, [
      '$ /Users/alice/web-app/bin/server --config /etc/web-app/config.yaml',
      '2026/12/29 10:14:02 web-app: cannot read "db-password" in namespace "production":',
      '  rpc error: code = FailedPrecondition desc = daemon is locked',
      'exit status 1',
    ].join('\n'))
    const options = await until('a search result', async () => {
      const found = await page.evaluate(OPTIONS)
      return found.length > 0 && found
    })
    return options[0].href === PASTED_TARGET ? undefined : `first result links ${options[0].href}, want ${PASTED_TARGET}`
  })

  await check('a pasted locked-daemon error lists its row first', async () => {
    await visit(page, `${base}/`)
    await paste(cdp, page, PASTED)
    const options = await until('a search result', async () => {
      const found = await page.evaluate(OPTIONS)
      return found.length > 0 && found
    })
    if (options[0].href !== PASTED_TARGET) return `first result links ${options[0].href}, want ${PASTED_TARGET}`
    if (!options[0].text.startsWith('daemon is locked')) return `first result reads ${JSON.stringify(options[0].text)}`
    if (options.some((o) => o.href.split('#')[0] === '/troubleshooting/errors' && o.href !== PASTED_TARGET)) {
      return 'the error page is also listed below the matching error'
    }
    return undefined
  })

  let home
  await check('Enter opens the row', async () => {
    home = await page.evaluate(HEADING)
    await mark(page)
    await pressEnter(cdp, page)
    await until(`the address ${PASTED_TARGET}`, async () =>
      (await page.evaluate('location.pathname + location.hash')) === PASTED_TARGET)
    const tag = await until('the element with the id daemon-locked', () =>
      page.evaluate(`document.getElementById('daemon-locked')?.tagName`))
    return tag === 'TR' ? undefined : `#daemon-locked is a ${tag}, want a table row (TR)`
  })

  await check('a result picked on another page outlines its row', async () => {
    await targeted(page)
    await sameDocument(page)
  })

  await check('Back and Forward work after a result picked on another page', async () => {
    const errorPage = await page.evaluate(HEADING)
    await page.evaluate('history.back(); true')
    await shown(page, 'Back', '/', home)
    await page.evaluate('history.forward(); true')
    await shown(page, 'Forward', ERRORS_PATH, errorPage)
    await targeted(page)
    await sameDocument(page)
  })

  await check('a direct link outlines its row', async () => {
    await visit(page, `${base}/`)
    await visit(page, `${base}${PASTED_TARGET}`)
    await targeted(page)
    const outline = await page.evaluate(`(({ outlineStyle, outlineWidth }) => outlineStyle + ' ' + outlineWidth)(getComputedStyle(document.getElementById('${ROW}')))`)
    return outline === 'solid 2px' ? undefined : `the row's outline is ${JSON.stringify(outline)}, want "solid 2px"`
  })

  let errorPage
  await check('a result picked on the error page outlines its row', async () => {
    await visit(page, `${base}/`)
    await visit(page, `${base}${ERRORS_PATH}`)
    errorPage = await page.evaluate(HEADING)
    await mark(page)
    await pickRow(cdp, page)
    await targeted(page)
    await sameDocument(page)
  })

  await check('Back and Forward work after a result picked on the error page', async () => {
    await page.evaluate(`document.querySelector('a[href="/"]').click(); true`)
    await shown(page, 'the link to the home page', '/', home)
    await page.evaluate('history.back(); true')
    await shown(page, 'Back', ERRORS_PATH, errorPage)
    await targeted(page)
    await page.evaluate('history.forward(); true')
    await shown(page, 'Forward', '/', home)
    await sameDocument(page)
  })

  await check('a content link from another page outlines its row', async () => {
    await withRowLink(cdp, page, `${base}${LINKING_PAGE}`, async () => {
      const linking = await page.evaluate(HEADING)
      await mark(page)
      await page.evaluate(`document.querySelector('article a[href="${PASTED_TARGET}"]').click(); true`)
      await until(`the address ${PASTED_TARGET}`, async () =>
        (await page.evaluate('location.pathname + location.hash')) === PASTED_TARGET)
      await targeted(page)
      await page.evaluate('history.back(); true')
      await shown(page, 'Back', LINKING_PAGE, linking)
      await page.evaluate('history.forward(); true')
      await shown(page, 'Forward', ERRORS_PATH, errorPage)
      await targeted(page)
      await sameDocument(page)
    })
  })

  await check('a plain word gets full-text results from the index', async () => {
    await visit(page, `${base}/`)
    await paste(cdp, page, WORD)
    await until(`an indexed result for ${JSON.stringify(WORD)}`, async () => {
      const found = await page.evaluate(OPTIONS)
      return found.some((o) => o.marked)
    })
    return undefined
  })

  await states(cdp, page, base)
  await narrow(cdp, page, base)
  await table(cdp, page, base)
  await captured(cdp, page, base)

  await check('the index was read, and every request went to the served site', async () => {
    if (!page.requests.some((url) => /\/_pagefind\/.*\.pf_(meta|index|fragment)$/.test(url))) {
      return 'no request for an index file was seen, so the requests for the index are not being watched'
    }
    const foreign = page.requests.filter((url) => /^(https?|wss?):/.test(url) && new URL(url).host !== host)
    return foreign.length === 0 ? undefined : `requests to another host: ${[...new Set(foreign)].join(', ')}`
  })

  if (failed > 0 && page.messages.length > 0) {
    console.log('browser console:')
    for (const message of [...new Set(page.messages)]) console.log(`  ${message.slice(0, 400)}`)
  }
}

async function main() {
  const arg = process.argv[2]
  if (process.argv.length !== 3 || !arg || !/^https?:\/\/[^/\s]+$/.test(arg.replace(/\/+$/, ''))) {
    console.error('usage: node scripts/verify-search.mjs <http-or-https-origin>   (for example http://127.0.0.1:8080)')
    process.exit(2)
  }
  const base = arg.replace(/\/+$/, '')
  const executable = process.env.CHROME_PATH || CHROME_BY_PLATFORM[process.platform]
  if (!executable || !existsSync(executable)) {
    console.error(`no Chrome at ${JSON.stringify(executable ?? '')}: set CHROME_PATH to the browser's executable`)
    process.exit(1)
  }

  const profile = await mkdtemp(path.join(tmpdir(), 'verify-search-'))
  const { child, endpoint } = startChrome(executable, profile)
  let cdp
  try {
    cdp = await connect(await endpoint)
    await run(cdp, base)
  } catch (err) {
    record('drive the browser', err.message)
  } finally {
    await stopChrome(child, cdp)
    await rm(profile, { recursive: true, force: true, maxRetries: 10, retryDelay: 200 })
  }

  console.log(`verify-search: ${checks} checks, ${failed} failed`)
  process.exit(failed === 0 ? 0 : 1)
}

await main()
