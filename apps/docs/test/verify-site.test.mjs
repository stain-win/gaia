// scripts/verify-site.mjs checks a server it does not trust. The install command
// that a served page states is compared with the one this checkout expects, and
// is never run as served (T-04-56): whoever controls the server must not be able
// to run anything on the machine that checks it.
//
// Every case below serves its own site on 127.0.0.1 and runs the real script
// against it. The hostile blocks only try to create a marker file in the case's
// own temporary folder.
import assert from 'node:assert/strict'
import { execFile } from 'node:child_process'
import { access, mkdtemp, readFile, rm } from 'node:fs/promises'
import { createServer } from 'node:http'
import { createServer as createTlsServer } from 'node:https'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { promisify } from 'node:util'
import { rewriteDefaultHost } from '../scripts/lib/docs-host-rewrite.mjs'
import { rawUrlOf, SKILLS, sourceOf } from '../scripts/lib/skills.mjs'

const APP_DIR = fileURLToPath(new URL('..', import.meta.url))
const HOST = 'https://docs.example.test'
const MARKDOWN = 'text/markdown; charset=utf-8'

const COMMAND = [
  'curl -fsSL --fail-early --create-dirs',
  ...SKILLS.map((skill) => `  -o ${sourceOf(skill)} ${HOST}${rawUrlOf(skill)}`)
].join(' \\\n')

/** The raw skills as a build for HOST serves them. */
async function rawSkills() {
  const from = JSON.parse(await readFile(path.join(APP_DIR, 'generated', 'site.json'), 'utf8')).defaultDocsHost
  const pages = new Map()
  for (const skill of SKILLS) {
    const text = await readFile(path.join(APP_DIR, '..', '..', sourceOf(skill)), 'utf8')
    pages.set(rawUrlOf(skill), rewriteDefaultHost(text, { from, to: HOST }))
  }
  return pages
}

/**
 * Serve a site whose skills index states `block`, run verify-site against it and
 * return its output and every path that curl asked for.
 */
async function verifyAgainst(t, block) {
  const pages = await rawSkills()
  pages.set('/skills.md', `# Agent skills\n\n\`\`\`sh\n${block}\n\`\`\`\n`)
  const curled = []
  const server = createServer((req, res) => {
    if ((req.headers['user-agent'] ?? '').startsWith('curl/')) curled.push(req.url)
    const body = pages.get(req.url)
    res.writeHead(body === undefined ? 404 : 200, { 'content-type': MARKDOWN })
    res.end(body ?? 'no such page\n')
  })
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
  t.after(() => new Promise((resolve) => server.close(resolve)))
  const base = `http://127.0.0.1:${server.address().port}`
  // The fake site fails most other checks, so the script exits non-zero.
  const out = await promisify(execFile)(process.execPath, [path.join(APP_DIR, 'scripts', 'verify-site.mjs'), base], {
    env: { ...process.env, DOCS_HOST: HOST },
    timeout: 60_000
  }).then((run) => run.stdout, (err) => err.stdout)
  assert.match(out, /^verify-site: \d+ checks, \d+ failed$/m, out)
  return { lines: out.split('\n').filter((line) => /install command/.test(line) && !/install command for http/.test(line)), curled }
}

const exists = (file) => access(file).then(() => true, () => false)

test('the expected command on the skills index installs every skill and stops at a missing one', async (t) => {
  const { lines, curled } = await verifyAgainst(t, COMMAND)
  assert.equal(lines.length, 2 + SKILLS.length, lines.join('\n'))
  for (const line of lines) assert.match(line, /^PASS /)
  assert.ok(curled.length > 0, 'curl never asked for a skill')
})

const FIRST = `-o ${sourceOf(SKILLS[0])} ${HOST}${rawUrlOf(SKILLS[0])}`

for (const [what, hostile] of [
  ['a command appended on its own line', (marker) => `${COMMAND}\ntouch ${marker}`],
  ['a command appended on the same line', (marker) => `${COMMAND} && touch ${marker}`],
  ['an extra -o pair', (marker) => `${COMMAND} \\\n  -o ${marker} ${HOST}${rawUrlOf(SKILLS[0])}`],
  ['a changed -o path', (marker) => COMMAND.replace(FIRST, () => `-o ${marker} ${HOST}${rawUrlOf(SKILLS[0])}`)],
  ['a changed URL', (marker) => COMMAND.replace(FIRST, () => `${FIRST}$(touch ${marker})`)]
]) {
  test(`a served install command with ${what} fails the check and runs nothing`, async (t) => {
    const dir = await mkdtemp(path.join(tmpdir(), 'gaia-hostile-'))
    t.after(() => rm(dir, { recursive: true, force: true }))
    const marker = path.join(dir, 'marker')
    const block = hostile(marker)
    assert.notEqual(block, COMMAND, 'the case did not change the command')
    const { lines, curled } = await verifyAgainst(t, block)
    assert.equal(await exists(marker), false, 'text from the served page was run')
    assert.deepEqual(curled, [], 'curl ran although the served command differs')
    assert.equal(lines.length, 1, lines.join('\n'))
    assert.match(lines[0], /^FAIL the skills index has one install command for every skill: /)
  })
}

/**
 * An https server on 127.0.0.1 with a certificate that only signs itself, the
 * path of that certificate, and the path of every request that got through.
 */
async function selfSigned(t) {
  const dir = await mkdtemp(path.join(tmpdir(), 'gaia-tls-'))
  t.after(() => rm(dir, { recursive: true, force: true }))
  const [key, cert] = ['key.pem', 'cert.pem'].map((name) => path.join(dir, name))
  await promisify(execFile)('openssl', ['req', '-x509', '-newkey', 'rsa:2048', '-nodes', '-days', '1',
    '-keyout', key, '-out', cert, '-subj', '/CN=127.0.0.1', '-addext', 'subjectAltName=IP:127.0.0.1'])
  const requests = []
  const server = createTlsServer({ key: await readFile(key), cert: await readFile(cert) }, (req, res) => {
    requests.push(req.url)
    res.writeHead(404, { 'content-type': MARKDOWN })
    res.end('no such page\n')
  })
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
  t.after(() => new Promise((resolve) => server.close(resolve)))
  return { base: `https://127.0.0.1:${server.address().port}`, cert, requests }
}

/** Run one of the check scripts and return its exit status and output. */
function runScript(name, base, env) {
  const args = [path.join(APP_DIR, 'scripts', name), base]
  return promisify(execFile)(process.execPath, args, { env: { ...process.env, ...env }, timeout: 60_000 }).then(
    ({ stdout, stderr }) => ({ status: 0, stdout, stderr }),
    ({ code, stdout, stderr }) => ({ status: code, stdout, stderr })
  )
}

// A path that only the check's raw client sends: the redirect checks have their
// own client, because fetch() rewrites such paths before they reach the wire.
const RAW_REQUEST = '/reference/cli/certs-create-ca/'

test('verify-site refuses a certificate nobody vouches for, whatever the environment says', async (t) => {
  const { base, requests } = await selfSigned(t)
  const { status, stdout } = await runScript('verify-site.mjs', base, { NODE_TLS_REJECT_UNAUTHORIZED: '0' })
  assert.equal(status, 1, stdout)
  assert.match(stdout, /^FAIL llms\.txt served as non-empty text\/plain: request failed/m)
  assert.deepEqual(requests, [], 'a request went over an unchecked connection')
})

test('verify-site checks an https origin whose certificate is trusted', async (t) => {
  const { base, cert, requests } = await selfSigned(t)
  const { stdout } = await runScript('verify-site.mjs', base, { NODE_EXTRA_CA_CERTS: cert })
  assert.match(stdout, /^verify-site: \d+ checks, \d+ failed$/m, stdout)
  assert.ok(requests.includes('/llms.txt'), 'the fetched requests did not arrive')
  assert.ok(requests.includes(RAW_REQUEST), 'the raw requests did not arrive over https')
})

test('verify-search takes an https origin, and says clearly that there is no browser', async () => {
  const { status, stderr } = await runScript('verify-search.mjs', 'https://docs.example.test', { CHROME_PATH: '/no/such/chrome' })
  assert.equal(status, 1, stderr)
  assert.match(stderr, /^no Chrome at "\/no\/such\/chrome": set CHROME_PATH/)
})

test('neither check script has a way to turn certificate checks off', async () => {
  for (const name of ['verify-site.mjs', 'verify-search.mjs']) {
    const source = await readFile(path.join(APP_DIR, 'scripts', name), 'utf8')
    assert.doesNotMatch(source, /rejectUnauthorized|ignore-certificate-errors|ignoreHTTPSErrors|allow-insecure|setIgnoreCertificateErrors/, name)
  }
})
