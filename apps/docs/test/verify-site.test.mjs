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
