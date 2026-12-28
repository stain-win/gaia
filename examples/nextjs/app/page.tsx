import { secretLength } from '../lib/secret-store'

// Rendered on each request: at build time there is no secret.
export const dynamic = 'force-dynamic'

// A server component reads the secret from lib/secret-store. Use it to query your
// database or call your upstream; never put it in the markup, and never pass it
// to another component.
export default function Page() {
  const length = secretLength()
  // One string: React puts comment marks between text and values in the HTML.
  const state = length === undefined ? 'Secret not loaded' : `Secret loaded (${length} characters)`

  return (
    <main>
      <h1>{state}</h1>
      <p>The value stays on the server.</p>
    </main>
  )
}
