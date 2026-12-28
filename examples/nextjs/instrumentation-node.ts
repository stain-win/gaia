// Fetches the secret once, at server start. Pages and routes get it from
// globalThis through lib/secret-store.ts: a module variable set here would not
// reach them. Nothing printed here holds anything derived from the value except
// its length.
import { loadSecret } from './lib/gaia'
import { secretLength } from './lib/secret-store'
import { explain, NAMESPACE, SECRET_ID } from './lib/startup-error'

try {
  await loadSecret()
  console.log(`nextjs: read ${NAMESPACE}/${SECRET_ID} over mTLS (${secretLength()} characters)`)
} catch (err) {
  // A thrown error would leave a server that stays up and answers 500 to
  // everything. There is no retry loop: restarting is left to whatever runs the app.
  console.error(`nextjs: ${explain(err).message}`)
  process.exit(1)
}
