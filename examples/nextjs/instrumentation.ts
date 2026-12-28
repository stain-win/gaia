// Next.js calls register() once when the server starts, and answers no request
// until it returns. `next build` does not call it, so building needs no daemon.
export async function register() {
  // The client needs Node.js; this is not loaded for the Edge runtime.
  if (process.env.NEXT_RUNTIME === 'nodejs') {
    await import('./instrumentation-node')
  }
}
