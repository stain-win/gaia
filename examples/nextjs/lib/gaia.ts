// The only module that talks to Gaia. `server-only` makes `next build` fail if a
// client component ever imports it. It does not stop a server component from
// passing the value on as a prop, so never do that.
import 'server-only'

import { createClient } from '@stain-win/gaia-client'
import { store } from './secret-store'
import { checkBundle, NAMESPACE, requireValue, SECRET_ID, type Bundle } from './startup-error'

/** One limit over connecting and reading the secret. */
const LIMIT_MS = 10_000

/** Connects over mTLS and reads the secret. */
async function fetchSecret(bundle: Bundle): Promise<string> {
  const client = await createClient(bundle)
  try {
    return await client.getSecret(NAMESPACE, SECRET_ID)
  } finally {
    await client.close()
  }
}

/** Reads the secret once, with the bundle the four GAIA_* variables name, and keeps it. */
export async function loadSecret(): Promise<void> {
  const bundle = checkBundle(process.env)

  // The client sets no time limit on reading a secret.
  let timer: NodeJS.Timeout | undefined
  const limit = new Promise<never>((_, reject) => {
    timer = setTimeout(() => reject(new Error(`no answer within ${LIMIT_MS / 1000}s`)), LIMIT_MS)
  })
  try {
    store.secret = requireValue(await Promise.race([fetchSecret(bundle), limit]))
  } finally {
    clearTimeout(timer)
  }
}
