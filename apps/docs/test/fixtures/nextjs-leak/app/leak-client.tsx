// DELIBERATE LEAK, TEST ONLY. DO NOT COPY: a client component must never get a secret.
// It shows only the length, so the page looks right. The whole value is in the
// HTML and the RSC payload all the same, because it is this component's prop.
'use client'

export default function LeakClient({ secret }: { secret?: string }) {
  // One string: React puts comment marks between text and values in the HTML.
  const state = secret === undefined ? 'Secret not loaded' : `Secret loaded (${[...secret].length} characters)`

  return <h1>{state}</h1>
}
