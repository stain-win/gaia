// Exact pins (T-02-24): package.json carries exact versions only, `next` and the
// `zod` override are the audited ones, and the lockfile resolves what
// package.json says. A drifting range or a hand-edited lockfile fails here.
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'

const readJson = async (rel) => JSON.parse(await readFile(new URL(rel, import.meta.url), 'utf8'))

const EXACT = /^\d+\.\d+\.\d+$/

// Names whose version is not exactly `x.y.z`, from a `{ name: version }` map.
export function inexact(map = {}) {
  return Object.entries(map)
    .filter(([, version]) => typeof version !== 'string' || !EXACT.test(version))
    .map(([name, version]) => `${name}@${version}`)
}

test('the exactness helper rejects ranges, tags and non-strings', () => {
  assert.deepEqual(inexact({ a: '1.2.3' }), [])
  assert.deepEqual(inexact({ a: '^1.2.3', b: '~1.2.3', c: '*', d: 'latest', e: '1.2', f: '>=1.0.0', g: '1.2.3-rc.1', h: 4 }), [
    'a@^1.2.3',
    'b@~1.2.3',
    'c@*',
    'd@latest',
    'e@1.2',
    'f@>=1.0.0',
    'g@1.2.3-rc.1',
    'h@4'
  ])
})

test('every dependency, devDependency and override version is exact', async () => {
  const pkg = await readJson('../package.json')
  assert.deepEqual(inexact(pkg.dependencies), [])
  assert.deepEqual(inexact(pkg.devDependencies), [])
  assert.deepEqual(inexact(pkg.overrides), [])
  for (const key of ['peerDependencies', 'optionalDependencies']) {
    assert.equal(pkg[key], undefined, `${key} is not allowed: it would resolve ranges outside the lockfile review`)
  }
})

test('next is 16.1.7 and the zod override is 4.1.13', async () => {
  const pkg = await readJson('../package.json')
  assert.equal(pkg.dependencies.next, '16.1.7')
  assert.equal(pkg.overrides.zod, '4.1.13')
})

test('the lockfile resolves next and zod to the pinned versions', async () => {
  const lock = await readJson('../package-lock.json')
  assert.equal(lock.packages['node_modules/next'].version, '16.1.7')
  assert.equal(lock.packages['node_modules/zod'].version, '4.1.13')
})

test('the lockfile root records the same dependency sets as package.json', async () => {
  const pkg = await readJson('../package.json')
  const lock = await readJson('../package-lock.json')
  const root = lock.packages['']
  assert.deepEqual(root.dependencies, pkg.dependencies)
  assert.deepEqual(root.devDependencies, pkg.devDependencies)
})
