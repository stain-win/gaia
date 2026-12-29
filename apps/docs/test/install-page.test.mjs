// The commands of /operations/install. Each download block runs in a real shell
// with `curl` and `wget` replaced by stubs that log their arguments, and every
// URL it asks for must be an asset the release has: one archive per platform of
// .goreleaser.yaml, named from the version WITHOUT the tag's leading "v", and
// the signed checksum list. The PowerShell blocks run when `pwsh` is on PATH.
import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { chmod, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import { parse as parseYaml } from 'yaml'

const APP_DIR = fileURLToPath(new URL('..', import.meta.url))
const REPO_ROOT = path.resolve(APP_DIR, '..', '..')

// A missing page reads as empty, so each case fails on its own assertion.
const page = await readFile(path.join(APP_DIR, 'content', 'operations', 'install.md'), 'utf8').catch(() => '')
const goreleaser = await readFile(path.join(REPO_ROOT, '.goreleaser.yaml'), 'utf8')
const { tag: TAG } = parseYaml(await readFile(path.join(APP_DIR, 'data', 'release.yaml'), 'utf8'))
const VERSION = TAG.replace(/^v/, '')
const BASE = `https://github.com/stain-win/gaia/releases/download/${TAG}/`

const titled = (s) => s[0].toUpperCase() + s.slice(1)
const archive = (goos, goarch) =>
  `gaia_${VERSION}_${titled(goos)}_${goarch === 'amd64' ? 'x86_64' : goarch}.${goos === 'windows' ? 'zip' : 'tar.gz'}`
const [build] = parseYaml(goreleaser).builds
const ARCHIVES = build.goos.flatMap((goos) => build.goarch.map((goarch) => archive(goos, goarch)))
const SIGNED = ['checksums.txt', 'checksums.txt.sigstore.json']

/** The text under one heading, up to the next heading of the same level or higher. */
function under(text, level, title) {
  const lines = text.split('\n')
  const start = lines.indexOf(`${'#'.repeat(level)} ${title}`)
  if (start < 0) return ''
  const rest = lines.slice(start + 1)
  let fenced = false
  const end = rest.findIndex((line) => {
    if (line.startsWith('```')) fenced = !fenced
    return !fenced && new RegExp(`^#{1,${level}} `).test(line)
  })
  return rest.slice(0, end < 0 ? undefined : end).join('\n')
}

const fences = (text, lang) =>
  [...text.matchAll(new RegExp('^```' + lang + '\\n([\\s\\S]*?)^```$', 'gm'))].map((m) => m[1])

/** The one block of a language under `## section` / `### platform`. */
function block(section, platform, lang) {
  const found = fences(under(under(page, 2, section), 3, platform), lang)
  assert.equal(found.length, 1, `one ${lang} block under ## ${section} / ### ${platform}`)
  return found[0]
}

// The machines each platform heading serves, as the shell reports them.
const UNIX = [
  { platform: 'Linux', system: 'Linux', machine: 'x86_64', goos: 'linux', goarch: 'amd64' },
  { platform: 'Linux', system: 'Linux', machine: 'aarch64', goos: 'linux', goarch: 'arm64' },
  { platform: 'macOS', system: 'Darwin', machine: 'x86_64', goos: 'darwin', goarch: 'amd64' },
  { platform: 'macOS', system: 'Darwin', machine: 'arm64', goos: 'darwin', goarch: 'arm64' }
]

const STUBS = {
  curl: '#!/bin/sh\nfor a in "$@"; do case "$a" in http*) echo "$a" >> "$CALLS" ;; esac; done\n',
  wget: '#!/bin/sh\nfor a in "$@"; do case "$a" in http*) echo "$a" >> "$CALLS" ;; esac; done\n',
  uname: '#!/bin/sh\ncase "$1" in -m) echo "$MACHINE" ;; *) echo "$SYSTEM" ;; esac\n',
  cosign: '#!/bin/sh\nexit "${COSIGN_EXIT:-0}"\n',
  tar: '#!/bin/sh\necho "tar $*" >> "$CALLS"\n',
  sudo: '#!/bin/sh\nexit 0\n'
}

/** Run a shell block on one machine; `files` are put in its directory first. */
async function run(script, { system, machine }, { files = {}, env = {} } = {}) {
  const dir = await mkdtemp(path.join(os.tmpdir(), 'gaia-install-'))
  try {
    for (const [name, text] of Object.entries(STUBS)) {
      await writeFile(path.join(dir, name), text)
      await chmod(path.join(dir, name), 0o755)
    }
    for (const [name, text] of Object.entries(files)) await writeFile(path.join(dir, name), text)
    const calls = path.join(dir, 'calls')
    await writeFile(calls, '')
    const { status } = spawnSync('bash', ['-c', script], {
      cwd: dir,
      env: { PATH: `${dir}:${process.env.PATH}`, CALLS: calls, SYSTEM: system, MACHINE: machine, ...env }
    })
    return { status, calls: (await readFile(calls, 'utf8')).split('\n').filter(Boolean) }
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
}

test('each platform downloads its own archive', async () => {
  for (const host of UNIX) {
    const { status, calls } = await run(block('Download', host.platform, 'bash'), host)
    assert.equal(status, 0)
    assert.deepEqual(calls, [BASE + archive(host.goos, host.goarch)], `${host.platform} on ${host.machine}`)
  }
})

test('every bash download command asks for an asset the release has', async () => {
  const blocks = fences(page, 'bash').filter((b) => b.includes('releases/download/'))
  assert.equal(blocks.length, 4, 'a download and a checksum block for Linux and for macOS')
  const seen = new Set()
  for (const host of UNIX) {
    for (const section of ['Download', 'Verify the download']) {
      const { calls } = await run(block(section, host.platform, 'bash'), host)
      assert.ok(calls.length > 0, `no download in ## ${section} / ### ${host.platform}`)
      for (const url of calls) {
        assert.ok(url.startsWith(BASE) && [...ARCHIVES, ...SIGNED].includes(url.slice(BASE.length)), `no such release asset: ${url}`)
        seen.add(url.slice(BASE.length))
      }
    }
  }
  assert.deepEqual([...seen].sort(), [...ARCHIVES.filter((a) => !a.endsWith('.zip')), ...SIGNED].sort())
})

test('the checksum commands pass only for a signed and matching archive', async () => {
  for (const host of UNIX) {
    const script = block('Verify the download', host.platform, 'bash')
    const name = archive(host.goos, host.goarch)
    const sums = `${createHash('sha256').update('release bytes').digest('hex')}  ${name}\n`
    const good = { [name]: 'release bytes', 'checksums.txt': sums }
    const status = async (files, env) => (await run(script, host, { files, env })).status
    const where = `${host.platform} on ${host.machine}`
    assert.equal(await status(good), 0, `${where}: a signed, matching archive`)
    assert.notEqual(await status(good, { COSIGN_EXIT: '1' }), 0, `${where}: a bad signature`)
    assert.notEqual(await status({ ...good, [name]: 'other bytes' }), 0, `${where}: a changed archive`)
    assert.notEqual(await status({ ...good, 'checksums.txt': '' }), 0, `${where}: an archive the list does not name`)
  }
})

test('the install commands unpack the archive that was downloaded', async () => {
  for (const host of UNIX) {
    const { status, calls } = await run(block('Install', host.platform, 'bash'), host)
    assert.equal(status, 0)
    assert.deepEqual(calls, [`tar -xzf ${archive(host.goos, host.goarch)} gaia`], `${host.platform} on ${host.machine}`)
  }
})

test('the PowerShell blocks build the tag and the file name from the version', () => {
  const download = block('Download', 'Windows', 'powershell')
  assert.ok(download.includes('releases/download/v$VERSION/gaia_${VERSION}_Windows_${ARCH}.zip'))
  const verify = block('Verify the download', 'Windows', 'powershell')
  assert.ok(verify.includes('releases/download/v$VERSION'))
  for (const script of [download, verify, block('Install', 'Windows', 'powershell')]) {
    assert.ok(script.includes(`\nVERSION=${VERSION}\n`), 'the version is set where make release-pins rewrites it')
    assert.ok(script.includes("if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'x86_64' }"))
  }
})

const pwsh = spawnSync('pwsh', ['-NoProfile', '-Command', 'exit 0']).status === 0
const skip = pwsh ? false : 'pwsh is not on PATH'

/**
 * Run a PowerShell block with the download cmdlets and cosign replaced. The paths
 * are relative so that `pwsh` may also be a wrapper around a container.
 */
async function runPowerShell(script, { processor, cosign = 0, files = {} }) {
  const dir = await mkdtemp(path.join(os.tmpdir(), 'gaia-install-'))
  try {
    for (const [name, text] of Object.entries(files)) await writeFile(path.join(dir, name), text)
    const preamble = [
      `$env:PROCESSOR_ARCHITECTURE = '${processor}'`,
      'function Invoke-WebRequest { param($Uri, $OutFile) Add-Content -Path calls -Value $Uri }',
      `function cosign { $global:LASTEXITCODE = ${cosign} }`
    ]
    await writeFile(path.join(dir, 'calls'), '')
    await writeFile(path.join(dir, 'block.ps1'), `${preamble.join('\n')}\n${script}`)
    const out = execFileSync('pwsh', ['-NoProfile', '-NonInteractive', '-Command', './block.ps1 *>&1'], { cwd: dir, encoding: 'utf8' })
    return { out, calls: (await readFile(path.join(dir, 'calls'), 'utf8')).split('\n').map((l) => l.trim()).filter(Boolean) }
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
}

test('in PowerShell each processor downloads its own archive', { skip }, async () => {
  for (const [processor, goarch] of [['AMD64', 'amd64'], ['ARM64', 'arm64']]) {
    const name = archive('windows', goarch)
    const download = await runPowerShell(block('Download', 'Windows', 'powershell'), { processor })
    assert.deepEqual(download.calls, [BASE + name])
    const verify = await runPowerShell(block('Verify the download', 'Windows', 'powershell'), { processor })
    assert.deepEqual(verify.calls, SIGNED.map((a) => BASE + a))
  }
})

test('the PowerShell check passes only for a signed and matching archive', { skip }, async () => {
  const script = block('Verify the download', 'Windows', 'powershell')
  const name = archive('windows', 'amd64')
  const sums = `${createHash('sha256').update('release bytes').digest('hex')}  ${name}\n`
  const good = { [name]: 'release bytes', 'checksums.txt': sums }
  const check = async (files, cosign) => (await runPowerShell(script, { processor: 'AMD64', cosign, files })).out
  assert.match(await check(good), new RegExp(`${name} is verified`))
  for (const [files, cosign] of [[good, 1], [{ ...good, [name]: 'other bytes' }, 0], [{ ...good, 'checksums.txt': '' }, 0], [{ 'checksums.txt': sums }, 0]]) {
    const out = await check(files, cosign)
    assert.doesNotMatch(out, /is verified/)
    assert.match(out, /NOT verified/)
  }
})

test('the archive names here match the GoReleaser name template', () => {
  assert.match(goreleaser, /\{\{ \.ProjectName \}\}_\n\s+\{\{- \.Version \}\}_\n\s+\{\{- title \.Os \}\}_/)
  assert.match(goreleaser, /eq \.Arch "amd64" \}\}x86_64/)
  assert.equal(ARCHIVES.length, 6)
})

test('the sections come in order, so verification is before installation', () => {
  assert.deepEqual(
    [...page.matchAll(/^## (.+)$/gm)].map((m) => m[1]),
    ['Download', 'Verify the download', 'Install', 'Check the installed version', 'Update']
  )
})

test('make release-pins reaches every place the page names the release', () => {
  // The two forms scripts/set-release-pins.sh rewrites on a page.
  const rest = page
    .replace(new RegExp(`(^|[^A-Za-z_])VERSION=${VERSION.replaceAll('.', '\\.')}(?=\\s|$)`, 'gm'), '$1')
    .replace(new RegExp(`^Gaia ${VERSION.replaceAll('.', '\\.')}$`, 'gm'), '')
  assert.notEqual(rest, page, 'the page names the release')
  assert.ok(!rest.includes(VERSION), `a ${VERSION} that make release-pins would leave behind`)
})

test('skipping the signature check appears only in a warning', () => {
  assert.ok(page.includes('--skip-signature'), 'the page says what the flag does')
  assert.ok(fences(page, '[a-z]*').every((b) => !b.includes('--skip-signature')), 'never in a command block')
  const quotes = page.match(/(^>.*\n?)+/gm) ?? []
  const warnings = quotes.filter((q) => q.startsWith('> [!WARNING]\n>\n'))
  const count = (text) => text.split('--skip-signature').length - 1
  assert.equal(count(warnings.join('')), count(page))
})

test('the page links the update reference for the flags', () => {
  assert.ok(page.includes('](/reference/cli/update)'))
})
