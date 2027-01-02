// HTTP acceptance check against the running docs container (D-13).
//
// Usage: node scripts/verify-site.mjs <http-or-https-origin>
// An https origin is checked with its certificate: an untrusted one fails every
// request, and nothing turns that off.
// Prints one `PASS <check>` or `FAIL <check>: <reason>` line per check and a
// final `verify-site: <n> checks, <m> failed`. Exit 0 all passed, 1 any
// failed, 2 bad usage.
import { spawnSync } from 'node:child_process'
import { mkdtemp, readdir, readFile, rm } from 'node:fs/promises'
import { request as httpRequest } from 'node:http'
import { request as httpsRequest } from 'node:https'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { parseManifest, RAW_URLS } from './check-urls.mjs'
import { rewriteDefaultHost } from './lib/docs-host-rewrite.mjs'
import { compareCommandOf, installAllArgsOf, installAllCommandOf, pageUrlOf, rawUrlOf, SKILLS, sourceOf } from './lib/skills.mjs'
import { hasUnclosedFence } from './lib/fence.mjs'
import { docsHost } from './lib/pages.mjs'
import { parseRedirects, twinOf } from './lib/redirects.mjs'

// Node reads this on every connection, so an environment that carries it would
// let any certificate pass.
delete process.env.NODE_TLS_REJECT_UNAUTHORIZED

const appDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const CLI_PAGE = '/reference/cli/clients-register'

let checks = 0
let failed = 0

function record(name, ok, reason) {
  checks++
  if (ok) {
    console.log(`PASS ${name}`)
  } else {
    failed++
    console.log(`FAIL ${name}: ${reason}`)
  }
}

async function get(base, urlPath, accept) {
  const headers = accept ? { Accept: accept } : {}
  const res = await fetch(base + urlPath, { headers, redirect: 'manual' })
  const body = await res.text()
  return { status: res.status, type: res.headers.get('content-type') ?? '', vary: res.headers.get('vary') ?? '', csp: res.headers.get('content-security-policy') ?? '', nosniff: res.headers.get('x-content-type-options') ?? '', body }
}

// One request with the path sent exactly as given. fetch()/URL would
// normalise `//host/`, `/\\host/` and dot segments before they reach the wire,
// which hides the very inputs a redirect check has to try.
function rawGet(base, rawPath) {
  const { protocol, hostname, port } = new URL(base)
  const request = protocol === 'https:' ? httpsRequest : httpRequest
  return new Promise((resolve, reject) => {
    const req = request({ host: hostname, port, path: rawPath, method: 'GET', agent: false }, (res) => {
      res.resume()
      res.on('end', () => resolve({ status: res.statusCode, location: res.headers.location }))
    })
    req.on('error', reject)
    req.end()
  })
}

// A Location that stays on this site: one leading slash, then a character that
// is neither a slash nor a backslash nor a control character.
const SAME_SITE_LOCATION = /^\/[^/\\\u0000-\u001f\u007f]/

// Run one check; an exception (connection refused, bad URL) is a failed check.
async function check(name, fn) {
  try {
    const reason = await fn()
    record(name, reason === undefined, reason)
  } catch (err) {
    record(name, false, `request failed: ${err.message}`)
  }
}

// Problem with a served markdown document, or undefined. Pages are served as
// text/markdown; the two agent index files (`/llms.txt`, `/llms-full.txt`) hold
// markdown too but are served as text/plain, the type agents expect for them.
function markdownProblem(res, want = 'text/markdown') {
  if (res.status !== 200) return `status ${res.status}, want 200`
  if (!res.type.startsWith(want)) return `content-type ${JSON.stringify(res.type)}, want ${want}`
  if (!res.type.toLowerCase().includes('charset=utf-8')) return `content-type ${JSON.stringify(res.type)} lacks charset=utf-8`
  if (res.body.trim() === '') return 'empty body'
  if (hasUnclosedFence(res.body)) return 'unclosed code fence'
  return undefined
}

async function main() {
  const args = process.argv.slice(2)
  // GitHub Pages sends no headers of ours, negotiates no markdown and redirects
  // no trailing slash. `ownServer` checks are left out there; redirects of
  // renamed pages are not, because a reader with an old link needs them.
  const staticHost = args.includes('--static-host')
  const ownServer = staticHost ? async () => {} : check
  const [arg, ...rest] = args.filter((value) => value !== '--static-host')
  if (rest.length !== 0 || !arg || !/^https?:\/\/[^/\s]+$/.test(arg.replace(/\/+$/, ''))) {
    console.error('usage: node scripts/verify-site.mjs [--static-host] <baseURL>   (for example http://127.0.0.1:8080)')
    process.exit(2)
  }
  const base = arg.replace(/\/+$/, '')
  const host = docsHost(appDir)

  let llms
  await check('llms.txt served as non-empty text/plain', async () => {
    llms = await get(base, '/llms.txt')
    if (llms.status !== 200) return `status ${llms.status}, want 200`
    if (!llms.type.startsWith('text/plain')) return `content-type ${JSON.stringify(llms.type)}, want text/plain`
    if (llms.body.trim() === '') return 'empty body'
    return undefined
  })

  const links = llms && llms.status === 200 ? [...llms.body.matchAll(/\]\((\S+?)\)/g)].map((m) => m[1]) : []
  await check('llms.txt lists at least one page link', async () => {
    if (links.length === 0) return 'no markdown links found'
    return undefined
  })

  // `/llms-full.txt` is checked by the link walk below (well-formed markdown, text/plain);
  // this keeps that check from disappearing silently if its link is dropped from llms.txt.
  await check('llms.txt links /llms-full.txt', async () => {
    if (!links.some((link) => link.endsWith('/llms-full.txt'))) return 'no link to /llms-full.txt'
    return undefined
  })

  for (const link of links) {
    let rel = null
    await check(`llms.txt link ${link} points at the docs host`, async () => {
      if (!link.startsWith(host + '/')) return `does not start with ${host}/`
      rel = link.slice(host.length)
      return undefined
    })
    if (rel === null) continue
    if (rel === '/llms-full.txt') {
      await check(`GET ${rel} is well-formed markdown served as text/plain`, async () => markdownProblem(await get(base, rel), 'text/plain'))
      continue
    }
    await check(`GET ${rel} is well-formed markdown`, async () => markdownProblem(await get(base, rel)))
  }

  await check(`GET ${CLI_PAGE} with Accept: text/html is text/html`, async () => {
    const res = await get(base, CLI_PAGE, 'text/html')
    if (res.status !== 200) return `status ${res.status}, want 200`
    if (!res.type.startsWith('text/html')) return `content-type ${JSON.stringify(res.type)}, want text/html`
    return undefined
  })

  // The policy must be on every kind of response, the 404 page included, and
  // must not name any other host or allow eval. 'wasm-unsafe-eval' lets the
  // search index's WebAssembly run and nothing else (D-14).
  const WANT_CSP = [
    "default-src 'self'",
    "script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'",
    "style-src 'self' 'unsafe-inline'",
    "img-src 'self' data:",
    "font-src 'self' data:",
    "connect-src 'self'",
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ]
  for (const [label, urlPath, accept] of [
    ['an HTML page', CLI_PAGE],
    ['the landing page', '/'],
    ['a .md copy', `${CLI_PAGE}.md`],
    ['negotiated markdown', CLI_PAGE, 'text/markdown'],
    ['the 404 page', '/no-such-page-csp-check'],
    ['llms.txt', '/llms.txt'],
  ]) {
    await ownServer(`${label} carries the same-site Content-Security-Policy and nosniff`, async () => {
      const res = await get(base, urlPath, accept)
      const got = res.csp.split(';').map((d) => d.trim()).filter(Boolean)
      const missing = WANT_CSP.filter((d) => !got.includes(d))
      const extra = got.filter((d) => !WANT_CSP.includes(d))
      if (missing.length || extra.length) return `policy ${JSON.stringify(res.csp)}: missing ${JSON.stringify(missing)}, unexpected ${JSON.stringify(extra)}`
      if (res.nosniff.toLowerCase() !== 'nosniff') return `X-Content-Type-Options ${JSON.stringify(res.nosniff)}, want nosniff`
      return undefined
    })
  }

  const META_CSP = WANT_CSP.filter((d) => !d.startsWith('frame-ancestors'))
  for (const urlPath of ['/', CLI_PAGE, '/no-such-page-csp-check']) {
    await check(`GET ${urlPath} repeats the policy in a meta tag`, async () => {
      const { body } = await get(base, urlPath)
      const tag = /<meta http-equiv="Content-Security-Policy" content="([^"]*)"/i.exec(body)?.[1] ?? ''
      const got = tag.replaceAll('&#x27;', "'").split(';').map((d) => d.trim()).filter(Boolean)
      if (got.join() !== META_CSP.join()) return `policy ${JSON.stringify(tag)}`
      return undefined
    })
  }

  await ownServer(`GET ${CLI_PAGE} with Accept: text/markdown is negotiated markdown with Vary: Accept`, async () => {
    const res = await get(base, CLI_PAGE, 'text/markdown')
    const problem = markdownProblem(res)
    if (problem) return problem
    if (!/\baccept\b/i.test(res.vary)) return `Vary ${JSON.stringify(res.vary)} does not contain Accept`
    return undefined
  })

  // The `.md` sibling asked for with `Accept: text/markdown` must be served as it is,
  // never rewritten again to a `.md.md` lookup (AGENT-01 adjacency).
  await check(`GET ${CLI_PAGE}.md with Accept: text/markdown is that page's markdown`, async () => {
    const res = await get(base, `${CLI_PAGE}.md`, 'text/markdown')
    const problem = markdownProblem(res)
    if (problem) return problem
    const first = res.body.split('\n', 1)[0]
    if (first !== '# gaia clients register') return `first line ${JSON.stringify(first)}, want "# gaia clients register"`
    return undefined
  })

  await ownServer(`GET ${CLI_PAGE} with Accept: text/markdown and GET ${CLI_PAGE}.md return the same body`, async () => {
    const negotiated = await get(base, CLI_PAGE, 'text/markdown')
    const sibling = await get(base, `${CLI_PAGE}.md`)
    if (negotiated.status !== 200 || sibling.status !== 200) return `statuses ${negotiated.status} and ${sibling.status}, want 200 and 200`
    if (negotiated.body === '') return 'empty body'
    if (negotiated.body !== sibling.body) return 'bodies differ'
    return undefined
  })

  await ownServer('GET / with Accept: text/markdown is markdown', async () => markdownProblem(await get(base, '/', 'text/markdown')))

  // An unknown URL is the custom 404 page, served with status 404 (UI-SPEC R4).
  await check('GET /no-such-page is the custom 404 page with status 404', async () => {
    const res = await get(base, '/no-such-page')
    if (res.status !== 404) return `status ${res.status}, want 404`
    if (!res.type.startsWith('text/html')) return `content-type ${JSON.stringify(res.type)}, want text/html`
    if (!res.body.includes('404: Page not found')) return 'body lacks "404: Page not found"'
    return undefined
  })

  // The trailing-slash redirect builds its Location from the request path.
  await ownServer('trailing-slash URL still redirects to the slashless page', async () => {
    const res = await rawGet(base, '/reference/cli/certs-create-ca/')
    if (res.status !== 301) return `status ${res.status}, want 301`
    if (res.location !== '/reference/cli/certs-create-ca') return `Location ${JSON.stringify(res.location)}`
    return undefined
  })
  for (const hostile of ['//example.com/', '///example.com/', '/%5Cexample.com/', '/%09/example.com/', '/%0d%0a/example.com/']) {
    await check(`GET ${hostile} does not redirect off the site`, async () => {
      const res = await rawGet(base, hostile)
      if (res.status >= 300 && res.status < 400 && !SAME_SITE_LOCATION.test(res.location ?? '')) {
        return `status ${res.status} with Location ${JSON.stringify(res.location)}`
      }
      return undefined
    })
  }

  // Every redirects.txt entry is a 301 with exactly the expected Location, for
  // the page, its .md twin and the trailing-slash form. Requests are raw and never
  // followed: a Location is compared as text, no other host is ever contacted.
  let redirectsText = ''
  try {
    redirectsText = await readFile(path.join(appDir, 'redirects.txt'), 'utf8')
  } catch (err) {
    if (err.code !== 'ENOENT') throw err
  }
  const redirects = parseRedirects(redirectsText)
  if (redirects.errors.length > 0) {
    record('redirects.txt is valid', false, redirects.errors.join('; '))
  }
  for (const { from, to } of redirects.entries) {
    for (const [requested, want] of [
      [from, to],
      [twinOf(from), twinOf(to)],
      [`${from}/`, from]
    ]) {
      await check(`GET ${requested} redirects 301 to ${want}`, async () => {
        const res = await rawGet(base, requested)
        if (res.status !== 301) return `status ${res.status}, want 301`
        if (res.location !== want) return `Location ${JSON.stringify(res.location)}, want ${JSON.stringify(want)}`
        return undefined
      })
    }
  }

  // The published-URL contract (D-09, D-10, D-11): every live manifest URL, that
  // is every urls.manifest line that is not a redirects.txt source, serves HTML
  // and its `.md` twin, and llms.txt advertises exactly that set. Dotted slugs
  // such as /troubleshooting/daemon.reachable are walked like any other page.
  let manifestText = ''
  let manifestRead = false
  try {
    manifestText = await readFile(path.join(appDir, 'urls.manifest'), 'utf8')
    manifestRead = true
  } catch (err) {
    record('urls.manifest is readable', false, err.message)
  }
  if (manifestRead) {
    const manifest = parseManifest(manifestText)
    if (manifest.errors.length > 0) record('urls.manifest is valid', false, manifest.errors.join('; '))
    const sources = new Set(redirects.entries.map((entry) => entry.from))
    // A published raw file (RAW_URLS) is not a page: it has no HTML form and no
    // `.md` twin. It is checked on its own (the skill checks below) and counted
    // in llms.txt as the raw URL.
    const raw = new Set(RAW_URLS)
    const live = manifest.urls.map((entry) => entry.url).filter((url) => !sources.has(url) && !raw.has(url))
    await check('urls.manifest lists at least one live page', async () => (live.length === 0 ? 'no live URL' : undefined))

    for (const url of live) {
      await check(`GET ${url} is text/html`, async () => {
        const res = await get(base, url, 'text/html')
        if (res.status !== 200) return `status ${res.status}, want 200`
        if (!res.type.startsWith('text/html')) return `content-type ${JSON.stringify(res.type)}, want text/html`
        return undefined
      })
      await check(`GET ${twinOf(url)} is well-formed markdown`, async () => markdownProblem(await get(base, twinOf(url))))
    }

    // A trailing slash on a dotted slug must still reach the slashless page.
    const dotted = live.find((url) => url.split('/').pop().includes('.'))
    if (dotted) {
      await ownServer(`GET ${dotted}/ redirects 301 to ${dotted}`, async () => {
        const res = await rawGet(base, `${dotted}/`)
        if (res.status !== 301) return `status ${res.status}, want 301`
        if (res.location !== dotted) return `Location ${JSON.stringify(res.location)}`
        return undefined
      })
    }

    // llms.txt link paths (host and `.md` stripped, /llms-full.txt aside) equal the live set.
    await check('llms.txt link paths equal the live urls.manifest pages', async () => {
      if (!llms || llms.status !== 200) return 'llms.txt was not served'
      const advertised = new Set()
      for (const link of links) {
        if (!link.startsWith(host + '/')) continue
        const rel = link.slice(host.length)
        if (rel === '/llms-full.txt') continue
        advertised.add(rel === '/index.md' ? '/' : raw.has(rel) ? rel : rel.replace(/\.md$/, ''))
      }
      const liveSet = new Set([...live, ...raw])
      const missing = [...liveSet].filter((url) => !advertised.has(url))
      const extra = [...advertised].filter((url) => !liveSet.has(url))
      if (missing.length > 0 || extra.length > 0) {
        return `not in llms.txt: [${missing.join(', ')}]; in llms.txt but not live: [${extra.join(', ')}]`
      }
      return undefined
    })
  }

  // The shipped skills (D-21, D-22): for each, the raw file, its page and the
  // install command must all be served, and the command must carry the host
  // under test.
  for (const skill of SKILLS) {
    const page = pageUrlOf(skill)
    const rawUrl = rawUrlOf(skill)
    await check(`GET ${rawUrl} is the raw skill served as text/markdown`, async () => {
      const res = await get(base, rawUrl)
      const problem = markdownProblem(res)
      if (problem) return problem
      if (!res.body.startsWith('---\n')) return `body starts with ${JSON.stringify(res.body.slice(0, 20))}, want the frontmatter fence`
      if (!res.body.split('\n').includes(`name: ${skill.name}`)) return `frontmatter lacks "name: ${skill.name}"`
      return undefined
    })
    await check(`GET ${page} is the HTML page next to the ${page}/ directory`, async () => {
      const res = await get(base, page, 'text/html')
      if (res.status !== 200) return `status ${res.status}, want 200`
      if (!res.type.startsWith('text/html')) return `content-type ${JSON.stringify(res.type)}, want text/html`
      return undefined
    })
    await check(`GET ${page}.md carries the install command for ${host}`, async () => {
      const res = await get(base, `${page}.md`)
      const problem = markdownProblem(res)
      if (problem) return problem
      const want = `curl -fsSL ${host}${rawUrl}`
      if (!res.body.includes(want)) return `no "${want}" in the install command`
      return undefined
    })
  }

  await checkInstallAll(base, host)
  await checkCompare(base, host)

  console.log(`verify-site: ${checks} checks, ${failed} failed`)
  process.exit(failed > 0 ? 1 : 0)
}

// Run curl with these arguments in a new temporary folder, then hand its result
// and the files it left there to `inspect`. No shell, and no environment but
// what curl needs: no proxy, and a home with no .curlrc.
async function curlInNewFolder(args, inspect) {
  const folder = await mkdtemp(path.join(tmpdir(), 'gaia-install-'))
  try {
    const run = spawnSync('curl', args, { cwd: folder, env: { PATH: process.env.PATH, HOME: folder }, encoding: 'utf8', timeout: 60_000 })
    if (run.error) throw run.error
    const written = (await readdir(folder, { recursive: true, withFileTypes: true }))
      .filter((entry) => !entry.isDirectory())
      .map((entry) => path.relative(folder, path.join(entry.parentPath, entry.name)))
      .sort()
    return await inspect(folder, run, written)
  } finally {
    await rm(folder, { recursive: true, force: true })
  }
}

// Undefined when exactly the files of these skills were written.
function writtenProblem(written, skills) {
  const want = skills.map(sourceOf).sort()
  if (written.join('\n') === want.join('\n')) return undefined
  return `wrote [${written.join(', ')}], want [${want.join(', ')}]`
}

const shBlocksOf = (markdown) => [...markdown.matchAll(/^```sh\n([\s\S]*?)\n```/gm)].map((m) => m[1])

// The command on the skills index that compares installed versions. It is only
// read and compared, never run.
async function checkCompare(base, host) {
  await check('the skills index has the command that compares installed versions', async () => {
    const res = await get(base, '/skills.md')
    const problem = markdownProblem(res)
    if (problem) return problem
    const blocks = shBlocksOf(res.body)
    if (blocks.length !== 2) return `${blocks.length} sh blocks, want 2`
    if (blocks[1] !== compareCommandOf(SKILLS, host)) return `the served command is not the expected one for ${host}`
    return undefined
  })
}

// The one command on the skills index that installs every skill (D-20).
//
// Nothing a server sends is ever run: whoever controls the server at `base`
// would run it on this machine. The served block has to equal the command this
// checkout expects, or nothing runs, and curl then gets arguments built from the
// same list, pointed at `base`, with no shell.
//
// After the install, once per skill with that skill's URL broken: curl must
// fail there and write nothing from that URL on. Breaking only the last URL
// would prove nothing, because curl exits with the status of its last transfer
// with or without --fail-early.
async function checkInstallAll(base, host) {
  let published = false
  await check('the skills index has one install command for every skill', async () => {
    const res = await get(base, '/skills.md')
    const problem = markdownProblem(res)
    if (problem) return problem
    const blocks = shBlocksOf(res.body).filter((block) => block.startsWith('curl '))
    if (blocks.length !== 1) return `${blocks.length} curl blocks, want 1`
    if (blocks[0] !== installAllCommandOf(SKILLS, host)) return `the served command is not the expected one for ${host}, so nothing was run`
    published = true
    return undefined
  })
  if (!published) return

  const args = installAllArgsOf(SKILLS, base)

  await check('the install command writes every skill, byte for byte as served and as committed', () =>
    curlInNewFolder(args, async (folder, run, written) => {
      if (run.status !== 0) return `exit ${run.status}: ${run.stderr.trim()}`
      const problem = writtenProblem(written, SKILLS)
      if (problem) return problem
      const defaultHost = JSON.parse(await readFile(path.join(appDir, 'generated', 'site.json'), 'utf8')).defaultDocsHost
      for (const skill of SKILLS) {
        const installed = await readFile(path.join(folder, sourceOf(skill)))
        const served = await fetch(base + rawUrlOf(skill))
        if (!installed.equals(Buffer.from(await served.arrayBuffer()))) return `${sourceOf(skill)} differs from ${rawUrlOf(skill)}`
        // The build puts its own docs host into the skill it serves.
        const committed = await readFile(path.join(appDir, '..', '..', sourceOf(skill)), 'utf8')
        if (!installed.equals(Buffer.from(rewriteDefaultHost(committed, { from: defaultHost, to: host }), 'utf8'))) {
          return `${sourceOf(skill)} differs from the committed skill`
        }
      }
      return undefined
    })
  )

  for (const [broken, skill] of SKILLS.entries()) {
    const url = base + rawUrlOf(skill)
    await check(`the install command fails and stops when the URL of ${skill.name} is missing`, () =>
      curlInNewFolder(
        args.map((arg) => (arg === url ? `${url}-missing` : arg)),
        async (folder, run, written) => {
          if (run.status === 0) return 'exit 0'
          return writtenProblem(written, SKILLS.slice(0, broken))
        }
      )
    )
  }
}

main().catch((err) => {
  console.error(`verify-site: ${err.message}`)
  process.exit(1)
})
