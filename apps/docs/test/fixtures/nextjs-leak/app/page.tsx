// DELIBERATE LEAK, TEST ONLY. DO NOT COPY: this page sends the secret to the browser.
// CI copies it over examples/nextjs/app to show that the browser leak scan
// notices (D-16, test/guides/nextjs-leak-scan.md). The build succeeds although
// lib/secret-store.ts imports `server-only`: that guards the import, not a value
// passed on as a prop.
import { store } from '../lib/secret-store'
import LeakClient from './leak-client'

export const dynamic = 'force-dynamic'

export default function Page() {
  return (
    <main>
      <LeakClient secret={store.secret} />
      <p>The value stays on the server.</p>
    </main>
  )
}
