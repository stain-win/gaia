// Browser check of the search box against the running docs site (D-15, D-16).
//
// Usage: node scripts/verify-search.mjs <baseURL>
// Prints one `PASS <check>` or `FAIL <check>: <reason>` line per check and a
// final `verify-search: <n> checks, <m> failed`. Exit 0 all passed, 1 any
// failed, 2 bad usage.
//
// CHROME_PATH names the browser; without it the platform's usual Chrome is
// used. Chrome is driven over the DevTools protocol with Node's own WebSocket,
// so the check adds no dependency. It starts its own headless browser with a
// temporary profile and stops only that browser.
//
// Text goes in as a paste event followed by the browser's own text insertion
// (`Input.insertText`), which is what a paste does to an input. The system
// clipboard is never read or written.
import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import { mkdtemp, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'

const PASTED = 'rpc error: code = FailedPrecondition desc = daemon is locked'
const PASTED_TARGET = '/troubleshooting/errors#daemon-locked'
// A plain word that many pages hold and no error message template matches, so
// only the full-text index can answer it. Without this the check would pass
// with the index broken: the matching error needs no index.
const WORD = 'passphrase'

const COMMAND_DEADLINE_MS = 15_000
const WAIT_DEADLINE_MS = 20_000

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

// One page, with every request of the page and of its workers recorded. The
// full-text index runs in a worker, so a list of the page's requests alone
// would not show where the index was read from.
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

// The search box the reader sees: the theme mounts it twice.
const BOX = `[...document.querySelectorAll('input[type=search]')].find((el) => el.offsetParent !== null)`
const OPTIONS = `[...document.querySelectorAll('[role=option]')].map((el) => ({
  href: el.getAttribute('href'),
  text: el.innerText,
  marked: el.querySelector('mark') !== null,
  group: el.parentElement.innerText.split('\\n')[0],
}))`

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

async function pressEnter(cdp, page) {
  const key = { key: 'Enter', code: 'Enter', windowsVirtualKeyCode: 13, nativeVirtualKeyCode: 13 }
  await cdp.send('Input.dispatchKeyEvent', { type: 'keyDown', text: '\r', ...key }, page.sessionId)
  await cdp.send('Input.dispatchKeyEvent', { type: 'keyUp', ...key }, page.sessionId)
}

async function run(cdp, base) {
  const page = await openPage(cdp)
  const host = new URL(base).host

  await check('the search box has its placeholder and accessible name', async () => {
    await visit(page, `${base}/`)
    const got = await page.evaluate(`[(${BOX}).placeholder, (${BOX}).getAttribute('aria-label')]`)
    const want = ['Search or paste an error…', 'Search documentation']
    return JSON.stringify(got) === JSON.stringify(want) ? undefined : `got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`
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

  await check('Enter opens the row', async () => {
    await pressEnter(cdp, page)
    await until(`the address ${PASTED_TARGET}`, async () =>
      (await page.evaluate('location.pathname + location.hash')) === PASTED_TARGET)
    const tag = await until('the element with the id daemon-locked', () =>
      page.evaluate(`document.getElementById('daemon-locked')?.tagName`))
    return tag === 'TR' ? undefined : `#daemon-locked is a ${tag}, want a table row (TR)`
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

  await check('the index was read, and every request went to the served site', async () => {
    if (!page.requests.some((url) => /\/_pagefind\/.*\.pf_(meta|index|fragment)$/.test(url))) {
      return 'no request for an index file was seen, so the requests of the index worker are not being watched'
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
  if (process.argv.length !== 3 || !arg || !/^http:\/\/[^/\s]+$/.test(arg.replace(/\/+$/, ''))) {
    console.error('usage: node scripts/verify-search.mjs <baseURL>   (for example http://127.0.0.1:8080)')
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
