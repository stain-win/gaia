import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import test from 'node:test'
import loader, { SEARCH_COMPONENT } from '../scripts/lib/search-panel-loader.mjs'

const file = fileURLToPath(new URL('../node_modules/nextra/dist/client/components/search.js', import.meta.url))

test("the loader switches off the fade in the installed Nextra's search panel", () => {
  const source = readFileSync(file, 'utf8')
  const changed = loader(source)
  assert.match(file, SEARCH_COMPONENT)
  assert.match(changed, /jsx\(ComboboxOptions, \{ transition: false,/)
  assert.equal(changed.replace('transition: false', 'transition: true'), source)
})

test('the loader stops the build when the component no longer matches', () => {
  assert.throws(() => loader('export const Search = () => null'), /search component changed/)
})
