import assert from 'node:assert/strict'
import { generateKeyPairSync } from 'node:crypto'
import { chmodSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import test, { after } from 'node:test'
import { checkBundle, explain, requireValue, StartupError } from './startup-error.ts'

// The URLs are written out here, not taken from the code under test, so a wrong
// one there fails.
const GUIDE = 'https://stain-win.github.io/integrations/nextjs'
const CERT_VALID = 'https://stain-win.github.io/troubleshooting/cert.valid'
const PERMISSIONS = 'https://stain-win.github.io/troubleshooting/cert.permissions'
const LOCKED = 'https://stain-win.github.io/troubleshooting/database.unlocked'
const POLICY = 'https://stain-win.github.io/troubleshooting/policy.access'
const REACHABLE = 'https://stain-win.github.io/troubleshooting/daemon.reachable'

const MARKER = 's3cr3t-marker-value-6f1d'

// A throwaway self-signed certificate with no key anywhere: it is only parsed.
const CERTIFICATE = `-----BEGIN CERTIFICATE-----
MIIBiDCCAS+gAwIBAgIUamxSa517Mxo5OAxYDebgNlIOv6gwCgYIKoZIzj0EAwIw
GTEXMBUGA1UEAwwOZ2FpYS10ZXN0LW9ubHkwIBcNMjYxMjI4MTMzMjUyWhgPMjEy
NjEyMDQxMzMyNTJaMBkxFzAVBgNVBAMMDmdhaWEtdGVzdC1vbmx5MFkwEwYHKoZI
zj0CAQYIKoZIzj0DAQcDQgAEj+yZsISmoTpdn7VPccqQdv+9TXzY7/3vLvEmU9/T
EMSNQqOFNxCCv27GiT2bYyVuWSip8Tni71LIFCSSQPa1jaNTMFEwHQYDVR0OBBYE
FCpAAb7MNcwrs4kn/wMBhL5YXfUzMB8GA1UdIwQYMBaAFCpAAb7MNcwrs4kn/wMB
hL5YXfUzMA8GA1UdEwEB/wQFMAMBAf8wCgYIKoZIzj0EAwIDRwAwRAIgCVRSIAxJ
cNnDFp4LKH0I4Vc3z2DMkdmZEmSYKNWQkQ4CIA1Av/r47Yak+HnX+Ywv7v+oKVEW
lyB77Mph5r/1l3gy
-----END CERTIFICATE-----
`
const PRIVATE_KEY = generateKeyPairSync('ec', { namedCurve: 'P-256' })
  .privateKey.export({ type: 'pkcs8', format: 'pem' })
  .toString()

const dirs: string[] = []
after(() => dirs.forEach((dir) => rmSync(dir, { recursive: true, force: true })))

const FILES = ['GAIA_CA_CERT', 'GAIA_CLIENT_CERT', 'GAIA_CLIENT_KEY'] as const

/** Three usable bundle files and the four variables that name them. */
function fixture(): Record<string, string | undefined> {
  const dir = mkdtempSync(path.join(os.tmpdir(), 'gaia-nextjs-'))
  dirs.push(dir)
  const write = (name: string, content: string) => {
    const file = path.join(dir, name)
    writeFileSync(file, content, { mode: 0o600 })
    return file
  }
  return {
    GAIA_ADDRESS: '127.0.0.1:1',
    GAIA_CA_CERT: write('ca.crt', CERTIFICATE),
    GAIA_CLIENT_CERT: write('nextjs.crt', CERTIFICATE),
    GAIA_CLIENT_KEY: write('nextjs.key', PRIVATE_KEY)
  }
}

/** The line `run` fails with. It is one line, in the shared format, and holds no marker. */
function failure(run: () => unknown, url: string): string {
  let caught: unknown
  try {
    run()
  } catch (err) {
    caught = err
  }
  assert.ok(caught instanceof StartupError, `expected a StartupError, got ${String(caught)}`)
  return line(caught, url)
}

function line(err: Error, url: string): string {
  assert.match(err.message, /^cannot read production\/database_url: .+\. Fix: .+\. See https:\/\/\S+$/)
  assert.ok(err.message.endsWith(` See ${url}`), `${err.message} should end with ${url}`)
  assert.ok(!err.message.includes('MARKER') && !err.message.includes(MARKER), err.message)
  return err.message
}

test('an unset variable is named, the address first', () => {
  for (const name of ['GAIA_ADDRESS', ...FILES]) {
    for (const value of [undefined, '']) {
      const env = { ...fixture(), [name]: value }
      assert.ok(failure(() => checkBundle(env), GUIDE).includes(`: ${name} is not set.`), name)
    }
  }
  assert.ok(failure(() => checkBundle({}), GUIDE).includes(': GAIA_ADDRESS is not set.'))
})

test('a missing file is named with its path, in the order CA, certificate, key', () => {
  const env = fixture()
  for (const name of FILES) env[name] = `${env[name]}.gone`
  for (const name of FILES) {
    const message = failure(() => checkBundle(env), CERT_VALID)
    assert.ok(message.includes(`${name} names ${env[name]}, and that file does not exist`), message)
    env[name] = env[name]!.replace(/\.gone$/, '')
  }
})

test('an unreadable file is a permission failure', { skip: process.getuid?.() === 0 }, () => {
  for (const name of FILES) {
    const env = fixture()
    chmodSync(env[name]!, 0o000)
    const message = failure(() => checkBundle(env), PERMISSIONS)
    assert.ok(message.includes(`${name} names ${env[name]}, and this process cannot open it (permission denied)`), message)
  }
})

// The client ignores a CA file that is not a certificate and then reports a
// connection deadline, as if the daemon were down. So the files are parsed here.
test('a file that is not what its variable says is named before anything is dialled', () => {
  const cases = [
    ['GAIA_CA_CERT', 'certificate', 'MARKER not a certificate\n'],
    ['GAIA_CA_CERT', 'certificate', ''],
    ['GAIA_CA_CERT', 'certificate', PRIVATE_KEY],
    ['GAIA_CA_CERT', 'certificate', '-----BEGIN CERTIFICATE-----\nMARKERnotbase64\n-----END CERTIFICATE-----\n'],
    ['GAIA_CLIENT_CERT', 'certificate', 'MARKER not a certificate\n'],
    ['GAIA_CLIENT_KEY', 'private key', 'MARKER not a key\n'],
    ['GAIA_CLIENT_KEY', 'private key', CERTIFICATE]
  ]
  for (const [name, kind, content] of cases) {
    const env = fixture()
    writeFileSync(env[name]!, content)
    const message = failure(() => checkBundle(env), CERT_VALID)
    assert.ok(message.includes(`${name} names ${env[name]}, and that file is not a PEM ${kind}`), message)
  }
})

test('a usable bundle is returned as the four values the client takes', () => {
  const env = fixture()
  assert.deepEqual(checkBundle(env), {
    address: env.GAIA_ADDRESS,
    caCertFile: env.GAIA_CA_CERT,
    clientCertFile: env.GAIA_CLIENT_CERT,
    clientKeyFile: env.GAIA_CLIENT_KEY
  })
})

/** An error as the client hands it on: a message and, often, a code. */
const clientError = (message: string, more: object = {}) => Object.assign(new Error(message), more)

test('daemon status codes map to their pages', () => {
  for (const [code, message, url, cause] of [
    [9, '9 FAILED_PRECONDITION: daemon is locked', LOCKED, 'the Gaia daemon is locked'],
    [7, '7 PERMISSION_DENIED: permission denied', POLICY, 'the policy of this client does not allow it'],
    [5, '5 NOT_FOUND: secret not found: nextjs/production/database_url', GUIDE, 'the daemon has no such secret for this client']
  ] as const) {
    const out = line(explain(clientError(message, { code })), url)
    assert.ok(out.includes(cause), out)
  }
})

// The daemon's own words for them (apps/gaia/daemon/revocation.go). It sends
// both with the status code of a policy refusal.
test('a revoked or unregistered client is not told to change its policy', () => {
  for (const [said, fix] of [
    ['client has been revoked', 'ask the operator, who may have revoked it on purpose'],
    ['client is not registered', 'gaia clients register nextjs']
  ]) {
    const out = line(explain(clientError(`7 PERMISSION_DENIED: ${said}`, { code: 7 })), CERT_VALID)
    assert.ok(out.includes(`: ${said}. Fix: `) && out.includes(fix), out)
    assert.ok(!out.includes('policy'), out)
  }
})

test('the deadline message names everything it can hide', () => {
  const out = line(explain(clientError('Failed to connect to Gaia daemon: Failed to connect before the deadline')), REACHABLE)
  for (const hidden of ['daemon is down', 'CA certificate is wrong', 'another CA', 'server certificate does not carry', 'IP address']) {
    assert.ok(out.includes(hidden), `${hidden} is missing from ${out}`)
  }
})

test('other answers and no answer at all are an unreachable daemon', () => {
  for (const err of [
    clientError('14 UNAVAILABLE: No connection established', { code: 14 }),
    clientError('2 UNKNOWN: transport\nerror', { code: 2 }),
    clientError('no answer within 10s')
  ]) {
    const out = line(explain(err), REACHABLE)
    assert.ok(out.includes('cannot reach the Gaia daemon: '), out)
  }
})

test('an OpenSSL error is a bundle problem, not an unreachable daemon', () => {
  const err = clientError('error:05800074:x509 certificate routines::key values mismatch', {
    code: 'ERR_OSSL_X509_KEY_VALUES_MISMATCH'
  })
  const out = line(explain(err), CERT_VALID)
  assert.ok(out.includes('key values mismatch'), out)
  assert.ok(!out.includes('cannot reach'), out)
})

test('a file the client itself cannot read is not an unreachable daemon', () => {
  const gone = (file: string, code: string) => clientError(`${code}: open '${file}'`, { code, path: file })
  line(explain(gone('/creds/nextjs.key', 'ENOENT')), CERT_VALID)
  line(explain(gone('/creds/nextjs.key', 'EACCES')), PERMISSIONS)
  const proto = line(explain(gone('/app/node_modules/x/proto/gaia-client.proto', 'ENOENT')), GUIDE)
  assert.ok(proto.includes('outputFileTracingIncludes'), proto)
})

test('a report already made is passed on as it is', () => {
  const made = explain(clientError('no answer within 10s'))
  assert.equal(explain(made), made)
})

test('an empty value is a failure and any other value is returned unchanged', () => {
  assert.ok(failure(() => requireValue(''), GUIDE).includes(': production/database_url is empty.'))
  assert.equal(requireValue(MARKER), MARKER)
})
