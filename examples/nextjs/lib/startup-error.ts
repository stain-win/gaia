// What can stop the server from starting. Each failure is one line with its
// cause, fix and docs page, and none holds anything taken from the secret or
// from the content of a bundle file.
//
// Only Node built-ins are imported, so `npm test` runs this file with Node alone.

import { createPrivateKey, X509Certificate } from 'node:crypto'
import { readFileSync } from 'node:fs'

export const NAMESPACE = 'production'
export const SECRET_ID = 'database_url'

const URL_GUIDE = 'https://stain-win.github.io/integrations/nextjs'
const URL_CERT_VALID = 'https://stain-win.github.io/troubleshooting/cert.valid'
const URL_PERMISSIONS = 'https://stain-win.github.io/troubleshooting/cert.permissions'
const URL_LOCKED = 'https://stain-win.github.io/troubleshooting/database.unlocked'
const URL_POLICY = 'https://stain-win.github.io/troubleshooting/policy.access'
const URL_REACHABLE = 'https://stain-win.github.io/troubleshooting/daemon.reachable'

/** Why the server cannot start, what to do and where to read more. */
export class StartupError extends Error {
  constructor(cause: string, fix: string, url: string) {
    // A wrapped error can span lines; the report is always one line.
    const oneLine = cause.split(/\s+/).join(' ').trim()
    super(`cannot read ${NAMESPACE}/${SECRET_ID}: ${oneLine}. Fix: ${fix}. See ${url}`)
  }
}

/** The four values the client is configured with. */
export type Bundle = {
  address: string
  caCertFile: string
  clientCertFile: string
  clientKeyFile: string
}

/**
 * Returns the configuration once all four variables are set and each bundle file
 * holds what its variable says.
 */
export function checkBundle(env: Record<string, string | undefined>): Bundle {
  const required = (name: string): string => {
    const value = env[name]
    if (!value) {
      throw new StartupError(`${name} is not set`, 'set the four GAIA_* variables, as compose.gaia.yaml does', URL_GUIDE)
    }
    return value
  }
  const bundle = {
    address: required('GAIA_ADDRESS'),
    caCertFile: required('GAIA_CA_CERT'),
    clientCertFile: required('GAIA_CLIENT_CERT'),
    clientKeyFile: required('GAIA_CLIENT_KEY')
  }
  checkFile('GAIA_CA_CERT', bundle.caCertFile, 'certificate')
  checkFile('GAIA_CLIENT_CERT', bundle.clientCertFile, 'certificate')
  checkFile('GAIA_CLIENT_KEY', bundle.clientKeyFile, 'private key')
  return bundle
}

// The client ignores a CA file that is not a certificate and then reports a
// connection deadline, as if the daemon were down. Its errors for the other two
// files name no path. So each file is read and parsed here first.
function checkFile(name: string, path: string, kind: 'certificate' | 'private key'): void {
  let content: string
  try {
    content = readFileSync(path, 'utf8')
  } catch (err) {
    const { code, message } = err as NodeJS.ErrnoException
    if (code === 'ENOENT') {
      throw new StartupError(
        `${name} names ${path}, and that file does not exist`,
        'mount the bundle that `gaia clients register nextjs` wrote and point the variable at it',
        URL_CERT_VALID
      )
    }
    if (code === 'EACCES') {
      throw new StartupError(
        `${name} names ${path}, and this process cannot open it (permission denied)`,
        'run the app as the user that registered the client; the key stays mode 0600, readable by that user only',
        URL_PERMISSIONS
      )
    }
    throw new StartupError(
      `${name} cannot be opened: ${path}: ${message}`,
      'point the variable at a file of the bundle that `gaia clients register nextjs` wrote',
      URL_CERT_VALID
    )
  }

  try {
    // Node also parses DER, which the client cannot use.
    if (!content.includes('-----BEGIN ')) throw new Error('no PEM header')
    if (kind === 'certificate') new X509Certificate(content)
    else createPrivateKey(content)
  } catch {
    throw new StartupError(
      `${name} names ${path}, and that file is not a PEM ${kind}`,
      'use the three files that `gaia clients register nextjs` wrote',
      URL_CERT_VALID
    )
  }
}

function unreachable(detail: string): StartupError {
  return new StartupError(
    `cannot reach the Gaia daemon: ${detail}`,
    'check that the daemon runs, that the three files come from it, and that GAIA_ADDRESS is a name (not an IP address) its server certificate carries',
    URL_REACHABLE
  )
}

/**
 * Maps an error met while starting to its cause and fix. A number in `code` is a
 * gRPC status the daemon answered with; a string is Node's own error code.
 */
export function explain(err: unknown): StartupError {
  if (err instanceof StartupError) return err
  const { code, path, message } = err as { code?: number | string; path?: string; message: string }

  switch (code) {
    case 9: // FAILED_PRECONDITION
      return new StartupError(
        'the Gaia daemon is locked',
        'unlock it (in the Docker Compose stack: docker compose restart daemon)',
        URL_LOCKED
      )
    case 7: // PERMISSION_DENIED
      // The daemon uses this code for a revoked or unregistered client too, and
      // a policy changes neither.
      if (message.includes('client has been revoked')) {
        return new StartupError(
          'client has been revoked',
          'ask the operator, who may have revoked it on purpose; only with their agreement register a new client name, import the secret under it and mount its bundle',
          URL_CERT_VALID
        )
      }
      if (message.includes('client is not registered')) {
        return new StartupError(
          'client is not registered',
          'register it with `gaia clients register nextjs`, import the secret and mount the bundle it wrote',
          URL_CERT_VALID
        )
      }
      return new StartupError(
        'the policy of this client does not allow it',
        'give nextjs read and list on nextjs/production/*',
        URL_POLICY
      )
    case 5: // NOT_FOUND
      return new StartupError(
        'the daemon has no such secret for this client',
        'import production/database_url for the client nextjs',
        URL_GUIDE
      )
    case 'ENOENT':
    case 'EACCES':
      // The client loads its .proto file from disk, next to its own code.
      if (path?.endsWith('.proto')) {
        return new StartupError(
          `the client cannot read its protocol file: ${message}`,
          'keep serverExternalPackages and outputFileTracingIncludes in next.config.mjs, then build again',
          URL_GUIDE
        )
      }
      // A file that could be read a moment ago.
      return new StartupError(
        `the client cannot read a file of the certificate bundle: ${message}`,
        "check that the three files of the bundle exist and that the app's user can read them",
        code === 'EACCES' ? URL_PERMISSIONS : URL_CERT_VALID
      )
  }

  // Raised before anything is dialled, for example by a key that belongs to
  // another certificate.
  if (typeof code === 'string' && code.startsWith('ERR_OSSL_')) {
    return new StartupError(
      `the client cannot set up TLS from the certificate bundle: ${message}`,
      'use the three files that `gaia clients register nextjs` wrote, all from the same registration',
      URL_CERT_VALID
    )
  }

  // The client reports every failed connection with this one message.
  if (message.startsWith('Failed to connect to Gaia daemon:')) {
    return unreachable(
      `${message}, which can mean the daemon is down, the CA certificate is wrong, the client certificate is from another CA, or GAIA_ADDRESS is an IP address or a name the server certificate does not carry`
    )
  }
  return unreachable(message)
}

/** The value the daemon sent, unless it is empty. */
export function requireValue(value: string): string {
  if (value === '') {
    throw new StartupError(
      `${NAMESPACE}/${SECRET_ID} is empty`,
      'import a value for the client nextjs that is not empty',
      URL_GUIDE
    )
  }
  return value
}
