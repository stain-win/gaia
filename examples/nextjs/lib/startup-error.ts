// Signatures only: the behaviour is written after the tests fail on it.
export const NAMESPACE = 'production'
export const SECRET_ID = 'database_url'

export class StartupError extends Error {}

export type Bundle = {
  address: string
  caCertFile: string
  clientCertFile: string
  clientKeyFile: string
}

export function checkBundle(env: Record<string, string | undefined>): Bundle {
  return { address: env.GAIA_ADDRESS ?? '', caCertFile: '', clientCertFile: '', clientKeyFile: '' }
}

export function explain(err: unknown): StartupError {
  return new StartupError(`not written: ${String(err).length}`)
}

export function requireValue(value: string): string {
  return value === '' ? 'not written' : value
}
