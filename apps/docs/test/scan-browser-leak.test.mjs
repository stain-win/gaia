// The browser leak scan (D-16): scripts/scan-browser-leak.mjs is run against a
// small HTTP server in this process and temporary folders. Each case states the
// exit code and the lines, because a crash also has an exit code: 0 clean,
// 1 leak found, 2 could not scan.
import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { randomBytes } from 'node:crypto'
import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises'
import { createServer } from 'node:http'
import os from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

const SCANNER = fileURLToPath(new URL('../scripts/scan-browser-leak.mjs', import.meta.url))

// Random on every run, so a passing test cannot depend on one value.
const VALUE = randomBytes(24).toString('hex')

const bytes = Buffer.from(VALUE)
const percent = [...bytes].map((b) => `%${b.toString(16).padStart(2, '0')}`).join('')
const ENCODINGS = {
  'Base64': bytes.toString('base64'),
  'URL-safe Base64': bytes.toString('base64url'),
  'Base64 of a text that holds it, one byte in': Buffer.from(`x${VALUE}y`).toString('base64'),
  'Base64 of a text that holds it, two bytes in': Buffer.from(`{"${VALUE}"}`).toString('base64'),
  'hex of its bytes': bytes.toString('hex'),
  'hex of its bytes in upper case': bytes.toString('hex').toUpperCase(),
  'percent-encoded': percent,
  'percent-encoded in upper case': percent.toUpperCase()
}

const page = (text) => `<!doctype html><html><body><h1>${text}</h1></body></html>`
const HTML = 'text/html; charset=utf-8'

/** What a clean app answers, by surface. */
const clean = () => ({
  html: { status: 200, type: HTML, body: page(`Secret loaded (${VALUE.length} characters)`) },
  rsc: { status: 200, type: 'text/x-component', body: '0:{"P":null}\n' },
  health: { status: 200, type: 'application/json', body: '{"status":"ok"}' },
  missing: { status: 404, type: HTML, body: page('404') }
})

async function serve(t, answers) {
  const server = createServer((req, res) => {
    let surface = 'missing'
    if (req.url === '/') surface = req.headers.rsc === '1' ? 'rsc' : 'html'
    else if (req.url === '/api/health') surface = 'health'
    const { status, type, body, headers = {} } = answers[surface]
    res.writeHead(status, { 'content-type': type, ...headers })
    res.end(body)
  })
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
  t.after(() => new Promise((resolve) => server.close(resolve)))
  return `http://127.0.0.1:${server.address().port}`
}

/** A temporary folder with the given files. */
async function folder(t, files = {}) {
  const dir = await mkdtemp(path.join(os.tmpdir(), 'gaia-scan-'))
  t.after(() => rm(dir, { recursive: true, force: true }))
  for (const [name, content] of Object.entries(files)) {
    await mkdir(path.dirname(path.join(dir, name)), { recursive: true })
    await writeFile(path.join(dir, name), content)
  }
  return dir
}

/** Run the scanner without blocking: the server above lives in this process. */
function run(args) {
  return new Promise((resolve, reject) => {
    const child = spawn(process.execPath, [SCANNER, ...args], { stdio: ['ignore', 'pipe', 'pipe'] })
    const chunks = []
    child.stdout.on('data', (d) => chunks.push(d))
    child.stderr.on('data', (d) => chunks.push(d))
    child.on('error', reject)
    child.on('close', (code) => {
      const out = Buffer.concat(chunks).toString()
      // Whatever the verdict, the value is never printed, in any form.
      for (const form of [VALUE, ...Object.values(ENCODINGS)]) {
        assert.ok(!out.includes(form), 'the scanner printed the value')
      }
      resolve({ code, out, lines: out.split('\n').filter((l) => l !== '') })
    })
  })
}

/** One scan of a server with `change` applied to the clean answers. */
async function scan(t, { change = () => {}, files = { 'chunks/app.js': 'console.log(1)' }, more = [] } = {}) {
  const answers = clean()
  change(answers)
  const url = await serve(t, answers)
  const sentinel = path.join(await folder(t, { value: `${VALUE}\n` }), 'value')
  const dir = await folder(t, files)
  const dirs = [dir, ...more].flatMap((d) => ['--dir', d])
  const result = await run([url, '--sentinel-file', sentinel, ...dirs])
  return { ...result, dir }
}

const leaks = (lines) => lines.filter((l) => l.startsWith('LEAK '))
const problems = (lines) => lines.filter((l) => l.startsWith('PROBLEM '))

test('a clean app: exit 0 and one line per surface with its size', async (t) => {
  const { code, lines, dir } = await scan(t)
  assert.equal(code, 0, lines.join('\n'))
  for (const surface of ['HTML (GET /)', 'RSC (GET / with RSC: 1)', 'health (GET /api/health)', 'error page (GET /', `folder ${dir}`]) {
    const found = lines.filter((l) => l.startsWith(`read ${surface}`))
    assert.equal(found.length, 1, `one line for ${surface}`)
    assert.match(found[0], /\b[1-9]\d* bytes$/)
  }
  assert.equal(lines.at(-1), 'scan-browser-leak: clean')
  assert.deepEqual(leaks(lines), [])
  assert.deepEqual(problems(lines), [])
})

const PLACES = {
  'the HTML': { name: 'LEAK HTML ', change: (a) => (a.html.body += VALUE) },
  'the RSC response': { name: 'LEAK RSC ', change: (a) => (a.rsc.body += VALUE) },
  'the health response': { name: 'LEAK health ', change: (a) => (a.health.body += VALUE) },
  'an error page': { name: 'LEAK error page ', change: (a) => (a.missing.body += VALUE) },
  'a response header': { name: 'LEAK health ', change: (a) => (a.health.headers = { 'x-debug': VALUE }) },
  'a static file': { name: 'LEAK file ', files: { 'chunks/deep/app.js': `const a="${VALUE}"` } },
  "a file's name": { name: 'LEAK file ', files: { [`media/${VALUE}.txt`]: 'x' } }
}

for (const [place, { name, change, files }] of Object.entries(PLACES)) {
  test(`the value in ${place}: exit 1, naming that surface only`, async (t) => {
    const { code, lines } = await scan(t, { change, files })
    assert.equal(code, 1, lines.join('\n'))
    assert.equal(leaks(lines).length, 1, lines.join('\n'))
    assert.ok(leaks(lines)[0].startsWith(name), lines.join('\n'))
    assert.deepEqual(problems(lines), [])
  })
}

test('the value in a file of a second folder, as public/ is', async (t) => {
  const more = await folder(t, { 'notes.txt': VALUE })
  const { code, lines } = await scan(t, { more: [more] })
  assert.equal(code, 1, lines.join('\n'))
  assert.ok(leaks(lines)[0].startsWith(`LEAK file ${path.join(more, 'notes.txt')}`), lines.join('\n'))
})

test('the value in two surfaces names both', async (t) => {
  const { code, lines } = await scan(t, {
    change: (a) => {
      a.html.body += VALUE
      a.rsc.body += VALUE
    }
  })
  assert.equal(code, 1)
  assert.deepEqual(
    leaks(lines).map((l) => l.split(' (')[0]),
    ['LEAK HTML', 'LEAK RSC']
  )
})

for (const [name, encoded] of Object.entries(ENCODINGS)) {
  test(`the value as ${name}: exit 1`, async (t) => {
    const { code, lines } = await scan(t, { change: (a) => (a.html.body += ` ${encoded} `) })
    assert.equal(code, 1, lines.join('\n'))
    assert.ok(leaks(lines)[0].startsWith('LEAK HTML '), lines.join('\n'))
  })
}

for (const [surface, label] of [['html', 'HTML'], ['rsc', 'RSC'], ['health', 'health'], ['missing', 'error page']]) {
  test(`an empty ${label} answer: exit 2`, async (t) => {
    const { code, lines } = await scan(t, { change: (a) => (a[surface].body = '') })
    assert.equal(code, 2, lines.join('\n'))
    assert.ok(problems(lines).some((l) => l.startsWith(`PROBLEM ${label} `) && l.includes('empty body')), lines.join('\n'))
    assert.equal(lines.at(-1), 'scan-browser-leak: could not scan')
  })
}

test('an RSC request answered with HTML: exit 2, the HTML was read twice', async (t) => {
  const { code, lines } = await scan(t, { change: (a) => (a.rsc.type = HTML) })
  assert.equal(code, 2, lines.join('\n'))
  assert.ok(problems(lines).some((l) => l.startsWith('PROBLEM RSC ') && l.includes('text/x-component')), lines.join('\n'))
})

for (const [what, surface, status] of [['a page that answers 500', 'html', 500], ['health that answers 503', 'health', 503], ['a missing path that answers 200', 'missing', 200]]) {
  test(`${what}: exit 2`, async (t) => {
    const { code, lines } = await scan(t, { change: (a) => (a[surface].status = status) })
    assert.equal(code, 2, lines.join('\n'))
    assert.ok(problems(lines).some((l) => l.includes(`answered ${status}`)), lines.join('\n'))
  })
}

for (const [what, text] of [['no length', 'Secret not loaded'], ['another length', `Secret loaded (1${VALUE.length} characters)`]]) {
  test(`a page that states ${what}: exit 2`, async (t) => {
    const { code, lines } = await scan(t, { change: (a) => (a.html.body = page(text)) })
    assert.equal(code, 2, lines.join('\n'))
    assert.ok(problems(lines).some((l) => l.includes(`${VALUE.length} characters`)), lines.join('\n'))
  })
}

test('a leak beside a surface that could not be read: exit 2, and the leak is still named', async (t) => {
  const { code, lines } = await scan(t, {
    change: (a) => {
      a.html.body += VALUE
      a.health.body = ''
    }
  })
  assert.equal(code, 2, lines.join('\n'))
  assert.ok(leaks(lines)[0].startsWith('LEAK HTML '), lines.join('\n'))
})

test('a folder with no file, or that is not there: exit 2', async (t) => {
  for (const more of [await folder(t), path.join(await folder(t), 'absent')]) {
    const { code, lines } = await scan(t, { more: [more] })
    assert.equal(code, 2, lines.join('\n'))
    assert.ok(problems(lines).some((l) => l.startsWith(`PROBLEM folder ${more}`)), lines.join('\n'))
  }
})

test('a server that cannot be reached: exit 2', async (t) => {
  const server = createServer()
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
  const url = `http://127.0.0.1:${server.address().port}`
  await new Promise((resolve) => server.close(resolve))
  const sentinel = path.join(await folder(t, { value: VALUE }), 'value')
  const { code, lines } = await run([url, '--sentinel-file', sentinel, '--dir', await folder(t, { a: 'b' })])
  assert.equal(code, 2, lines.join('\n'))
  for (const label of ['HTML', 'RSC', 'health', 'error page']) {
    assert.ok(problems(lines).some((l) => l.startsWith(`PROBLEM ${label} `) && l.includes('cannot be reached')), label)
  }
})

test('a sentinel that is short, not hex, or unreadable: exit 2, without printing it', async (t) => {
  const url = await serve(t, clean())
  const dir = await folder(t, { a: 'b' })
  const bad = await folder(t, { short: VALUE.slice(0, 31), words: 'not-hex-but-longer-than-thirty-two-characters' })
  for (const [file, reason] of [['short', 'at least 32'], ['words', 'hex digits'], ['absent', 'ENOENT']]) {
    const { code, out } = await run([url, '--sentinel-file', path.join(bad, file), '--dir', dir])
    assert.equal(code, 2, out)
    assert.ok(out.includes(reason), out)
    assert.ok(!out.includes(VALUE.slice(0, 31)) && !out.includes('not-hex-but'), 'printed the file')
  }
})

test('missing or unknown arguments: exit 2 with the usage', async (t) => {
  const sentinel = path.join(await folder(t, { value: VALUE }), 'value')
  const dir = await folder(t, { a: 'b' })
  for (const args of [
    [],
    ['--sentinel-file', sentinel, '--dir', dir],
    ['http://127.0.0.1:1', '--dir', dir],
    ['http://127.0.0.1:1', '--sentinel-file', sentinel],
    ['http://127.0.0.1:1', '--sentinel-file', sentinel, '--dir'],
    ['not a url', '--sentinel-file', sentinel, '--dir', dir],
    // The value given as an argument by mistake must not come back in the message.
    ['http://127.0.0.1:1', VALUE, '--sentinel-file', sentinel, '--dir', dir],
    ['http://127.0.0.1:1', '--sentinel-file', VALUE, '--dir', dir]
  ]) {
    const { code, out } = await run(args)
    assert.equal(code, 2, out)
    assert.match(out, /scan-browser-leak/)
  }
})
