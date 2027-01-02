import assert from 'node:assert/strict'
import { fileURLToPath } from 'node:url'
import test from 'node:test'
import { metaPolicy } from '../scripts/lib/csp.mjs'

test('the pages repeat the policy of the Caddyfile, without the part a meta tag cannot carry', () => {
  const policy = metaPolicy(fileURLToPath(new URL('..', import.meta.url)))
  assert.match(policy, /^default-src 'self'; script-src 'self' /)
  assert.match(policy, /form-action 'self'$/)
  assert.doesNotMatch(policy, /frame-ancestors/)
})
