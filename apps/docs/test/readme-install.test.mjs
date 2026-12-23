// The root README's install commands (outside the shipped-surfaces gate). Each
// download block runs in a real shell with `curl` and `wget` replaced by stubs
// that log their arguments, and every URL it asks for must be an asset the
// release has. Asset names follow the archive name_template in .goreleaser.yaml,
// which uses the version WITHOUT the tag's leading "v".
import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { chmod, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

const REPO_ROOT = path.resolve(fileURLToPath(new URL('..', import.meta.url)), '..', '..')
const TAG = 'v1.2.3-rc.4'
const BASE = `https://github.com/stain-win/gaia/releases/download/${TAG}/`
const ASSETS = [
  'gaia_1.2.3-rc.4_Linux_x86_64.tar.gz',
  'gaia_1.2.3-rc.4_Linux_arm64.tar.gz',
  'gaia_1.2.3-rc.4_Darwin_x86_64.tar.gz',
  'gaia_1.2.3-rc.4_Darwin_arm64.tar.gz',
  'gaia_1.2.3-rc.4_Windows_x86_64.zip',
  'checksums.txt',
  'checksums.txt.sigstore.json'
]

const readme = await readFile(path.join(REPO_ROOT, 'README.md'), 'utf8')
const fences = (lang) => [...readme.matchAll(new RegExp('^```' + lang + '\\n([\\s\\S]*?)^```$', 'gm'))].map((m) => m[1])

// Answers the releases list the way GitHub does while every release is a
// pre-release: `releases/latest` is a 404 body with no tag_name in it.
const STUB = `#!/bin/sh
for a in "$@"; do
  case "$a" in
    *api.github.com*/releases/latest) printf '{\\n  "message": "Not Found"\\n}\\n' ;;
    *api.github.com*/releases\\?per_page=1) printf '[\\n  {\\n    "tag_name": "${TAG}",\\n    "body": "\\\\"tag_name\\\\": \\\\"v0\\\\""\\n  }\\n]\\n' ;;
    http*) echo "$a" >> "$URL_LOG" ;;
  esac
done
`

async function downloads(script) {
  const dir = await mkdtemp(path.join(os.tmpdir(), 'gaia-readme-'))
  try {
    for (const name of ['curl', 'wget']) {
      await writeFile(path.join(dir, name), STUB)
      await chmod(path.join(dir, name), 0o755)
    }
    const log = path.join(dir, 'urls')
    await writeFile(log, '')
    execFileSync('sh', ['-c', script], { cwd: dir, env: { PATH: `${dir}:${process.env.PATH}`, URL_LOG: log } })
    return (await readFile(log, 'utf8')).split('\n').filter(Boolean)
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
}

// Only the lines that look up and fetch; extracting and `sudo mv` stay out.
const fetchLines = (block) => block.split('\n').filter((l) => /^(TAG|VERSION)=|^(wget|curl) /.test(l)).join('\n')

test('every README download command asks for an asset the release has', async () => {
  const blocks = fences('bash').filter((b) => /releases\/download\//.test(b))
  assert.equal(blocks.length, 6, 'five platform blocks and the checksum block')
  const seen = new Set()
  for (const block of blocks) {
    // The checksum block says it reuses TAG from the block above it.
    const urls = await downloads((/^TAG=/m.test(block) ? '' : `TAG=${TAG}\n`) + fetchLines(block))
    assert.ok(urls.length > 0, `no download in:\n${block}`)
    for (const url of urls) {
      assert.ok(url.startsWith(BASE) && ASSETS.includes(url.slice(BASE.length)), `no such release asset: ${url}`)
      seen.add(url.slice(BASE.length))
    }
  }
  assert.deepEqual([...seen].sort(), ASSETS.filter((a) => !a.endsWith('.zip')).sort())
})

test('the PowerShell block builds the tag and the file name the same way', () => {
  const [block] = fences('powershell').filter((b) => /releases\/download\//.test(b))
  assert.match(block, /releases\?per_page=1"\)\[0\]\.tag_name/)
  assert.match(block, /^\$VERSION = \$TAG -replace '\^v', ''$/m)
  assert.ok(block.includes('releases/download/$TAG/gaia_${VERSION}_Windows_x86_64.zip'))
})

test('the archive names here match the GoReleaser name template', async () => {
  const goreleaser = await readFile(path.join(REPO_ROOT, '.goreleaser.yaml'), 'utf8')
  assert.match(goreleaser, /\{\{ \.ProjectName \}\}_\n\s+\{\{- \.Version \}\}_\n\s+\{\{- title \.Os \}\}_/)
  assert.match(goreleaser, /eq \.Arch "amd64" \}\}x86_64/)
})
