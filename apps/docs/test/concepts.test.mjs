// The concepts page (DOCS-03) must hold the same status-code contract as the proto:
// the codes its "When a fetch fails" section lists equal the codes the GetSecret
// comment in proto/gaia-client.proto lists, so a contract change that forgets the
// page fails here (D-24). The key types, certificate lifetimes and the passphrase
// rule it states are compared with the Go sources the same way (DOCS-07).
import assert from 'node:assert/strict'
import { existsSync, readFileSync } from 'node:fs'
import test from 'node:test'

const PAGE = new URL('../content/concepts.md', import.meta.url)
const PROTO = new URL('../../../proto/gaia-client.proto', import.meta.url)
const CERT_GENERATION = new URL('../../gaia/certs/generate.go', import.meta.url)
const CONFIG_DEFAULTS = new URL('../../gaia/config/config.go', import.meta.url)
const PASSPHRASE_RULE = new URL('../../gaia/encrypt/utils.go', import.meta.url)

const CODES = [
  'OK',
  'FAILED_PRECONDITION',
  'PERMISSION_DENIED',
  'NOT_FOUND',
  'UNAUTHENTICATED',
  'INTERNAL',
  'INVALID_ARGUMENT',
  'RESOURCE_EXHAUSTED'
]
const CODE_RE = new RegExp(`(?<![A-Za-z_])(?:${CODES.join('|')})(?![A-Za-z_])`, 'g')

// The sorted set of gRPC code names found in a text. A markdown-escaped underscore
// (`PERMISSION\_DENIED`) counts as the code it spells.
export function statusCodes(text) {
  return [...new Set((text.replaceAll('\\_', '_').match(CODE_RE) ?? []))].sort()
}

// The body of the H2 section with the given title, up to the next H2 (or the end).
export function section(md, title) {
  const lines = md.split('\n')
  const start = lines.findIndex((line) => line === `## ${title}`)
  if (start === -1) return null
  const rest = lines.slice(start + 1)
  const end = rest.findIndex((line) => line.startsWith('## '))
  return (end === -1 ? rest : rest.slice(0, end)).join('\n')
}

// The comment block written above `rpc GetSecret(` in the proto, comment markers removed.
export function getSecretComment(proto) {
  const lines = proto.split('\n')
  const rpc = lines.findIndex((line) => line.includes('rpc GetSecret('))
  if (rpc === -1) return null
  const block = []
  for (let i = rpc - 1; i >= 0 && lines[i].trim().startsWith('//'); i--) {
    block.unshift(lines[i].trim().replace(/^\/\/ ?/, ''))
  }
  return block.join('\n')
}

// Sentences (split on a full stop or a blank line) that contain the needle.
export function sentencesWith(md, needle) {
  return md
    .split(/(?<=[.!?])\s+|\n\s*\n/)
    .filter((sentence) => sentence.includes(needle))
}

const page = () => {
  assert.ok(existsSync(PAGE), 'apps/docs/content/concepts.md exists')
  return readFileSync(PAGE, 'utf8')
}

test('statusCodes returns the sorted set of known code names in a text', () => {
  const fixture =
    'FAILED_PRECONDITION when locked; PERMISSION_DENIED and `NOT_FOUND`; PERMISSION\\_DENIED again; ' +
    'UNAUTHENTICATED, INTERNAL. Not codes: DENIED, PRECONDITION_X, OKAY, NOT_FOUNDS.'
  assert.deepEqual(statusCodes(fixture), [
    'FAILED_PRECONDITION',
    'INTERNAL',
    'NOT_FOUND',
    'PERMISSION_DENIED',
    'UNAUTHENTICATED'
  ])
  assert.deepEqual(statusCodes('nothing here'), [])
})

test('the concepts page has one H1 and the four required H2 sections', () => {
  const md = page()
  assert.match(md, /^---\ntitle: "Concepts"\ndescription: ".+"\n---\n/)
  assert.equal(md.split('\n').filter((line) => /^# [^#]/.test(line)).length, 1)
  for (const title of [
    'Clients, namespaces and records',
    'Locked and unlocked',
    'Identity and mTLS',
    'When a fetch fails'
  ]) {
    assert.notEqual(section(md, title), null, `missing H2 "${title}"`)
  }
})

test('the status codes in "When a fetch fails" equal the GetSecret codes in gaia-client.proto', () => {
  const fromProto = statusCodes(getSecretComment(readFileSync(PROTO, 'utf8')) ?? '')
  assert.ok(fromProto.length >= 4, `the proto GetSecret comment lists codes (got ${fromProto})`)
  const fromPage = statusCodes(section(page(), 'When a fetch fails') ?? '')
  assert.deepEqual(fromPage, fromProto)
})

test('the page says ListSecrets and gaia exec are policy checked', () => {
  const failing = section(page(), 'When a fetch fails') ?? ''
  assert.match(failing, /`ListSecrets`[^.]*`gaia exec`[^.]*policy checked/)
  assert.match(failing, /both `list` and `read`/)
  assert.doesNotMatch(failing, /without a policy check/)
})

test('the page explains --server-name and that certificate verification stays on', () => {
  const identity = section(page(), 'Identity and mTLS') ?? ''
  assert.match(identity, /--server-name/)
  assert.match(identity, /verification[^.]*(stay|stays|must stay|remain|remains) on/i)
  assert.match(identity, /gaia-admin/)
  for (const mode of ['0644', '0600', '0700']) assert.ok(identity.includes(mode), `mode ${mode}`)
})

test('the page documents the lock lifecycle and the exit code of a failed unlock', () => {
  const locked = section(page(), 'Locked and unlocked') ?? ''
  assert.match(locked, /FAILED_PRECONDITION/)
  assert.match(locked, /exit(s)? with code 3/)
  assert.match(locked, /gaia unlock/)
})

test('dev and unsafe mode appear only in a sentence that says "not for production"', () => {
  const md = page()
  for (const needle of ['--unsafe', 'gaia dev', 'unsafe mode', 'dev mode']) {
    for (const sentence of sentencesWith(md, needle)) {
      assert.match(sentence, /not for production/i, `"${needle}" outside a "not for production" sentence: ${sentence}`)
    }
  }
})

// The source of the Go function with the given name, up to its closing brace.
export function goFunc(src, name) {
  const start = src.indexOf(`\nfunc ${name}(`)
  if (start === -1) return null
  return src.slice(start, src.indexOf('\n}', start))
}

// The first captured group. A constant that is no longer where it was fails the
// test by name instead of comparing the page with nothing.
const constant = (text, re, what) => {
  const match = text?.match(re)
  assert.ok(match, `${what} not found in the Go sources`)
  return match[1]
}

test('the key types on the page are the ones certs/generate.go creates', () => {
  const src = readFileSync(CERT_GENERATION, 'utf8')
  const rsaBits = (fn) => constant(goFunc(src, fn), /rsa\.GenerateKey\(rand\.Reader, (\d+)\)/, `${fn} RSA size`)
  const curve = (fn) => constant(goFunc(src, fn), /ecdsa\.GenerateKey\(elliptic\.P(\d+)\(\)/, `${fn} curve`)
  const ca = rsaBits('generateCA')
  const server = rsaBits('generateCert')
  const client = curve('generateClientCert')
  assert.equal(curve('generateClientCertData'), client, 'both client certificate generators use one curve')

  const identity = section(page(), 'Identity and mTLS') ?? ''
  assert.match(identity, new RegExp(`certificate authority uses an RSA-${ca} key`))
  assert.match(identity, new RegExp(`server certificate an RSA-${server} key`))
  assert.match(identity, new RegExp(`client certificate[^.]* an ECDSA P-${client} key`))
})

test('the certificate lifetimes on the page are the defaults of config/config.go', () => {
  const src = readFileSync(CONFIG_DEFAULTS, 'utf8')
  const days = constant(src, /\bCertExpiryDays:\s+(\d+),/, 'default CertExpiryDays')
  const caDays = constant(src, /\bCAExpiryDays:\s+(\d+),/, 'default CAExpiryDays')

  const identity = section(page(), 'Identity and mTLS') ?? ''
  assert.match(identity, new RegExp(`server and client certificates are valid for ${days} days`))
  assert.match(identity, new RegExp(`certificate authority for ${caDays} days`))
})

test('the passphrase rule on the page is the one encrypt/utils.go enforces', () => {
  const src = readFileSync(PASSPHRASE_RULE, 'utf8')
  const bits = constant(src, /minEntropy := (\d+)(?:\.0)?\b/, 'minEntropy')

  const locked = section(page(), 'Locked and unlocked') ?? ''
  assert.match(locked, new RegExp(`at least ${bits} bits of estimated entropy`))
})

test('internal links are root-relative and carry no .md suffix', () => {
  const md = page().replace(/```[\s\S]*?```/g, '')
  const links = [...md.matchAll(/\]\(([^)\s]+)\)/g)].map((m) => m[1])
  assert.ok(links.length >= 5, 'the page links to the pages its table points at')
  for (const link of links) {
    assert.match(link, /^[/#]/, `root-relative or in-page: ${link}`)
    assert.doesNotMatch(link, /\.md(#|$)/, `no .md suffix: ${link}`)
  }
})
