// D-17, D-18: a change to a skill file needs a higher version, and a change to the
// interface of a skill needs a higher major version. The check compares the
// working tree with a base commit; CI runs it on every pull request and push.
// Each rule is tried here in a temporary git repository.
import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import { checkSkillVersions } from '../scripts/check-skill-versions.mjs'
import { interfaceOf } from '../scripts/lib/skill-interface.mjs'
import { SKILLS, sourceOf } from '../scripts/lib/skills.mjs'

const APP_DIR = fileURLToPath(new URL('..', import.meta.url))
const SCRIPT = path.join(APP_DIR, 'scripts', 'check-skill-versions.mjs')

const BASE = SKILLS[0].name
const GO = 'consuming-gaia-secrets-go'
const skillFile = (name) => sourceOf({ name })
const pageFile = (name) => `apps/docs/content/skills/${name}.md`

// The body of every fixture skill: one of each kind of name a skill depends on.
const BODY = `
# A skill

Check with \`gaia status\`. It exits non-zero on \`PERMISSION_DENIED\`.

\`\`\`sh
cd ~/gaia-compose
REF=main
docker compose run --rm admin clients register my-service -o /creds/my-service --json
echo "$GAIA_ADDRESS" > seed/address.txt
curl -fsSL "https://github.com/stain-win/gaia/archive/$REF.tar.gz"
\`\`\`
`

const skillText = (name, { version = '1.0.0', requiresBase = '1.0.0', body = BODY, frontName = name } = {}) => {
  const metadata = version === null ? '' : `metadata:\n  version: "${version}"\n${name === BASE ? '' : `  requires-base: "${requiresBase}"\n`}`
  return `---\nname: ${frontName}\ndescription: A skill.\n${metadata}---\n${body}`
}

const pageText = (name, versions) =>
  `# ${name}\n\n## Changelog\n\n${versions.map((v) => `### ${v}\n\nWhat changed.\n`).join('\n')}`

function sh(cwd, ...args) {
  return execFileSync('git', ['-c', 'user.name=t', '-c', 'user.email=t@example.test', '-c', 'commit.gpgsign=false', ...args], { cwd, encoding: 'utf8' })
}

/**
 * A repository with every listed skill committed, as `at(name)` describes it at
 * the base: undefined for the default skill, null for one that is not there yet.
 * `change` then edits the working tree; `check` compares it with that commit.
 */
async function repo(t, at = () => undefined) {
  const root = await mkdtemp(path.join(tmpdir(), 'gaia-skill-versions-'))
  t.after(() => rm(root, { recursive: true, force: true }))
  const write = async (rel, text) => {
    await mkdir(path.dirname(path.join(root, rel)), { recursive: true })
    await writeFile(path.join(root, rel), text, 'utf8')
  }
  await write('README.md', 'fixture\n')
  for (const { name } of SKILLS) {
    const options = at(name)
    if (options === null) continue
    await write(skillFile(name), skillText(name, options))
    await write(pageFile(name), pageText(name, ['1.0.0']))
  }
  sh(root, 'init', '-q')
  sh(root, 'add', '.')
  sh(root, 'commit', '-q', '-m', 'base')
  return {
    root,
    write,
    /** The skill as `options` describes it, with a changelog entry for its version. */
    set: async (name, options = {}, versions = [options.version ?? '1.0.0']) => {
      await write(skillFile(name), skillText(name, options))
      await write(pageFile(name), pageText(name, versions))
    },
    check: (options) => checkSkillVersions({ root, base: 'HEAD', ...options })
  }
}

const one = (problems, ...parts) => {
  assert.equal(problems.length, 1, `want one problem, got:\n${problems.join('\n')}`)
  for (const part of parts) assert.ok(problems[0].includes(part), `${JSON.stringify(part)} is not in: ${problems[0]}`)
}

test('an unchanged tree passes', async (t) => {
  const { check } = await repo(t)
  assert.deepEqual(await check(), [])
})

test('a skill that is not at the base, or has no version there, needs 1.0.0 or higher', async (t) => {
  for (const [what, at] of [['absent', null], ['unversioned', { version: null }]]) {
    await t.test(what, async (t) => {
      const tree = await repo(t, (name) => (name === GO ? at : undefined))
      await tree.set(GO, { version: '0.9.0' })
      one(await tree.check(), GO, '1.0.0')
      await tree.set(GO, { version: null })
      one(await tree.check(), GO, 'metadata.version')
      // No major rule without a base version, whatever the text now says.
      for (const version of ['1.0.0', '1.2.0']) {
        await tree.set(GO, { version, body: `${BODY}\nRun \`gaia doctor --bundle\`.\n` })
        assert.deepEqual(await tree.check(), [], version)
      }
    })
  }
})

test('any changed byte needs a higher version, compared by number', async (t) => {
  const tree = await repo(t, (name) => (name === GO ? { version: '1.0.9' } : undefined))
  const body = `${BODY} `
  for (const version of ['1.0.9', '1.0.8', '0.9.9']) {
    await tree.set(GO, { version, body })
    one(await tree.check(), GO, 'changed', '1.0.9')
  }
  for (const version of ['1.0.10', '1.1.0', '2.0.0']) {
    await tree.set(GO, { version, body })
    assert.deepEqual(await tree.check(), [], version)
  }
  // A lower version alone is a change too.
  await tree.set(GO, { version: '1.0.8' })
  one(await tree.check(), GO, '1.0.9')
})

const INTERFACE_CHANGES = [
  ['a command', (b) => b.replace('gaia status', 'gaia doctor'), ['removed command gaia status', 'added command gaia doctor']],
  ['a command of the admin container', (b) => b.replace('clients register', 'clients list'), ['removed command gaia clients register', 'added command gaia clients list']],
  ['a long flag', (b) => b.replace(' --json', ' --json --force'), ['added flag --force']],
  ['a short flag', (b) => b.replace(' -o /creds', ' /creds'), ['removed flag -o']],
  ['a variable used with a dollar sign', (b) => b.replace('$GAIA_ADDRESS', '$GAIA_SERVER'), ['removed variable GAIA_ADDRESS', 'added variable GAIA_SERVER']],
  ['an assigned variable', (b) => `${b}\n\`\`\`sh\nGAIA_TIMEOUT=5s ./run\n\`\`\`\n`, ['added variable GAIA_TIMEOUT']],
  ['a file path', (b) => b.replace('seed/address.txt', 'seed/host.txt'), ['removed path seed/address.txt', 'added path seed/host.txt']],
  ['a file name in inline code', (b) => `${b}\nEdit \`compose.my-service.yaml\`.\n`, ['added path compose.my-service.yaml']],
  ['a referenced skill', (b) => `${b}\nUse ${BASE}-nextjs as well.\n`, [`added skill ${BASE}-nextjs`]]
]

test('an interface change needs a higher major version, and the message lists what changed', async (t) => {
  for (const [what, change, listed] of INTERFACE_CHANGES) {
    await t.test(what, async (t) => {
      const tree = await repo(t)
      const body = change(BODY)
      assert.notEqual(body, BODY, 'the case changes the skill')
      for (const version of ['1.0.1', '1.1.0']) {
        await tree.set(GO, { version, body })
        one(await tree.check(), GO, 'major', ...listed)
      }
      await tree.set(GO, { version: '2.0.0', body })
      assert.deepEqual(await tree.check(), [])
    })
  }
})

test('a new name in the header of a skill needs a higher major version', async (t) => {
  const tree = await repo(t)
  await tree.set(GO, { version: '1.0.1', frontName: 'gaia-go' })
  one(await tree.check(), GO, 'major', `removed name ${GO}`, 'added name gaia-go')
})

test('text that keeps every name needs a patch version only, also a moved pin', async (t) => {
  const tree = await repo(t)
  const pins = BODY.replace('REF=main', 'REF=v1.2.3')
  assert.notEqual(pins, BODY)
  assert.deepEqual(interfaceOf(skillText(GO, { body: pins })), interfaceOf(skillText(GO)))
  const listing = (version) => `${BODY}\n\`\`\`gomod\ngithub.com/stain-win/gaia/libs/go ${version}\n\`\`\`\n`
  assert.deepEqual(interfaceOf(skillText(GO, { body: listing('v0.0.1') })), interfaceOf(skillText(GO, { body: listing('v0.0.2') })))
  await tree.set(GO, { body: pins })
  one(await tree.check(), GO, 'changed')
  await tree.set(GO, { version: '1.0.1', body: pins })
  assert.deepEqual(await tree.check(), [])
})

test('a changed skill needs a changelog entry for its new version on its page', async (t) => {
  const tree = await repo(t)
  await tree.set(GO, { version: '1.0.1', body: `${BODY} ` }, ['1.0.0'])
  one(await tree.check(), GO, pageFile(GO), '### 1.0.1')
  // The heading counts only under ## Changelog.
  await tree.write(pageFile(GO), `# x\n\n### 1.0.1\n\nElsewhere.\n\n${pageText(GO, ['1.0.0'])}`)
  one(await tree.check(), '### 1.0.1')
  await rm(path.join(tree.root, pageFile(GO)))
  one(await tree.check(), pageFile(GO))
})

test('a language skill cannot need a base version that the base skill has not reached', async (t) => {
  const tree = await repo(t)
  await tree.set(GO, { version: '1.0.1', requiresBase: '1.0.1' })
  one(await tree.check(), GO, 'requires-base 1.0.1', `${BASE} is 1.0.0`)
  await tree.set(BASE, { version: '1.0.1' }, ['1.0.1', '1.0.0'])
  assert.deepEqual(await tree.check(), [])
})

test('a skill that the list no longer has is reported as a notice', async (t) => {
  const tree = await repo(t)
  await tree.write(`.claude/skills/${BASE}-old/SKILL.md`, 'old\n')
  sh(tree.root, 'add', '.')
  sh(tree.root, 'commit', '-q', '-m', 'old skill')
  await rm(path.join(tree.root, `.claude/skills/${BASE}-old`), { recursive: true })
  const notices = []
  assert.deepEqual(await tree.check({ onNotice: (m) => notices.push(m) }), [])
  assert.equal(notices.length, 1)
  assert.match(notices[0], /consuming-gaia-secrets-old/)
})

test('a gRPC code and other capital words are not environment variables', () => {
  const names = interfaceOf(skillText(GO, {
    body: 'A `PERMISSION_DENIED` answer.\n\n```sh\n# NOT_FOUND means TLS\n[ "$code" == UNAVAILABLE ]\ncode=DEADLINE_EXCEEDED\n```\n'
  })).filter((n) => n.startsWith('variable '))
  assert.deepEqual(names, [])
})

test('a gRPC code that a skill gains needs a patch version only', async (t) => {
  const tree = await repo(t)
  const body = [
    BODY,
    'A `NOT_FOUND` answer means no such secret.',
    '',
    '```text',
    'the daemon answered with one of',
    '  PERMISSION_DENIED: the policy does not allow it',
    '```',
    '',
    '```sh',
    '# the client prints',
    '#   UNAUTHENTICATED: the certificate was revoked',
    '  UNAVAILABLE: the daemon is not there',
    '```'
  ].join('\n')
  await tree.set(GO, { version: '1.0.1', body })
  assert.deepEqual(await tree.check(), [])
})

test('a variable counts where it is assigned or used with a dollar sign', () => {
  const body = [
    '```sh',
    'cat > compose.yaml <<EOF',
    '    user: "${GAIA_UID}:${GAIA_GID}"',
    '    environment:',
    '      GAIA_ADDRESS: "daemon:50051"',
    '      - GAIA_CA_CERT=/creds/ca.crt',
    'EOF',
    '```',
    '',
    '```ts',
    'const address = process.env.GAIA_LISTING_ONLY',
    '```'
  ].join('\n')
  assert.deepEqual(
    interfaceOf(skillText(GO, { body })).filter((n) => n.startsWith('variable ')),
    ['variable GAIA_ADDRESS', 'variable GAIA_CA_CERT', 'variable GAIA_GID', 'variable GAIA_UID']
  )
})

test('a closing tag and a bare extension are not file paths', () => {
  const body = 'A `.ts` file and a `.env.local` file.\n\n```text\n<h1>ready</h1>\n```\n'
  assert.deepEqual(
    interfaceOf(skillText(GO, { body })).filter((n) => n.startsWith('path ')),
    ['path .env.local']
  )
})

test('rewrapping prose does not change the interface', () => {
  const wrapped = 'Install with `go get\ngithub.com/stain-win/gaia/libs/go/client` or `gaia\nstatus`.\n'
  const straight = 'Install with `go get github.com/stain-win/gaia/libs/go/client` or `gaia status`.\n'
  assert.deepEqual(interfaceOf(skillText(GO, { body: wrapped })), interfaceOf(skillText(GO, { body: straight })))
})

test('the real skills yield the names they are known to depend on', async () => {
  const names = interfaceOf(await readFile(path.join(APP_DIR, '..', '..', skillFile(BASE)), 'utf8'))
  for (const name of [
    `name ${BASE}`,
    'command gaia status',
    'command gaia clients register',
    'command gaia secrets import',
    'flag --policy',
    'variable GAIA_ADDRESS',
    'variable GAIA_CLIENT_KEY',
    'path compose.my-service.yaml',
    'path /creds/ca.crt',
    `skill ${GO}`
  ]) {
    assert.ok(names.includes(name), `${name} is not in:\n${names.join('\n')}`)
  }
  assert.ok(!names.includes('variable PERMISSION_DENIED'))
})

test('an unknown base ref, or one that starts with a dash, is an error and not a pass', async (t) => {
  const { root } = await repo(t)
  await assert.rejects(checkSkillVersions({ root, base: 'no-such-ref' }), /not a commit/)
  await assert.rejects(checkSkillVersions({ root, base: '--output=/tmp/x' }), /not a plain git ref/)
  await assert.rejects(checkSkillVersions({ root, base: '' }), /not a plain git ref/)
  await assert.rejects(checkSkillVersions({ root }), /not a plain git ref/)
})

test('a control character in a skill does not reach the message', async (t) => {
  const tree = await repo(t)
  await tree.set(GO, { version: '1.0.1', body: `${BODY}\nRead \`/creds/\u001b[31mred\`.\n` })
  const problems = await tree.check()
  one(problems, 'major')
  assert.ok(!/[\u0000-\u001f\u007f-\u009f]/.test(problems[0]), JSON.stringify(problems[0]))
})

test('the script takes a base ref and nothing else, so no option can skip the check', () => {
  const run = (...args) => spawnSync(process.execPath, [SCRIPT, ...args], { encoding: 'utf8' })
  for (const args of [[], ['--base'], ['--base', ''], ['--base', '-x'], ['--base', 'HEAD', '--skip'], ['--allow', 'HEAD']]) {
    const result = run(...args)
    assert.equal(result.status, 2, `${JSON.stringify(args)}: ${result.stderr}`)
    assert.match(result.stderr, /usage:/)
  }
  const unknown = run('--base', 'no-such-ref')
  assert.equal(unknown.status, 1)
  assert.match(unknown.stderr, /not a commit/)
})
