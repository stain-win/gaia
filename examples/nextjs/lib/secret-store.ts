// The secret, held in memory. It is kept on globalThis because Next.js bundles
// the startup hook apart from the pages and routes: a variable of this module,
// set at startup, would still be empty in a page.
import 'server-only'

const shared = globalThis as typeof globalThis & { __gaia?: { secret?: string } }

export const store = (shared.__gaia ??= {})

/**
 * The only thing about the value that this app ever shows, or undefined while
 * there is none.
 */
export function secretLength(): number | undefined {
  return store.secret === undefined ? undefined : [...store.secret].length
}
