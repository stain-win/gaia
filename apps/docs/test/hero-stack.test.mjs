// The hero stack (deploy/docker): the sample app mounts its own client bundle and
// nothing else under ./state, so it cannot read another client's key or the
// daemon's certificates, and both Go programs pin one published client version.
//
// The mount helper is tested on known-bad documents first (the old whole-folder
// mount among them), then run over the real compose.yaml.
import assert from 'node:assert/strict'
import { existsSync } from 'node:fs'
import { readFile } from 'node:fs/promises'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import { parse } from 'yaml'

const REPO_ROOT = path.resolve(fileURLToPath(new URL('..', import.meta.url)), '..', '..')
const APP_BUNDLE = 'state/creds/sample-app'
// The services that write or manage state, and so may mount more of it.
const STATE_OWNERS = new Set(['init', 'daemon', 'register', 'admin'])

/** A volume entry, short (`src:dst:ro`) or long form, as one shape. */
function volume(entry) {
  if (typeof entry === 'string') {
    const [source, target, mode = ''] = entry.split(':')
    return { source, target, readOnly: mode.split(',').includes('ro'), createsHostPath: true }
  }
  return {
    source: entry.source,
    target: entry.target,
    readOnly: entry.read_only === true,
    createsHostPath: entry.bind?.create_host_path !== false
  }
}

/** True for `./state`, anything under it, and any folder that contains it. */
function reachesState(source) {
  const clean = path.posix.normalize(source).replace(/\/$/, '')
  return clean === '.' || clean.startsWith('..') || clean === 'state' || clean.startsWith('state/')
}

/**
 * The problems of a compose document's mounts.
 *
 * @param {string} text
 * @returns {string[]}
 */
export function mountProblems(text) {
  const services = parse(text, { merge: true }).services
  const problems = []
  const app = (services.app?.volumes ?? []).map(volume)
  if (app.length !== 1) {
    problems.push(`app must have exactly one volume, it has ${app.length}`)
  }
  for (const v of app) {
    if (path.posix.normalize(v.source) !== APP_BUNDLE) problems.push(`app mounts ${v.source}, not ./${APP_BUNDLE}`)
    if (!v.readOnly) problems.push(`app mounts ${v.source} writable`)
    if (v.createsHostPath) problems.push(`app lets Docker create ${v.source} when it is missing`)
  }
  for (const [name, service] of Object.entries(services)) {
    if (name === 'app' || STATE_OWNERS.has(name)) continue
    for (const v of (service.volumes ?? []).map(volume)) {
      if (reachesState(v.source)) problems.push(`${name} mounts ${v.source}, which only ${[...STATE_OWNERS].join(', ')} may`)
    }
  }
  return problems
}

const bundleMount = `
      - type: bind
        source: ./state/creds/sample-app
        target: /creds
        read_only: true
        bind:
          create_host_path: false`
const stack = (appVolumes, extra = '') => `services:\n  app:\n    volumes:${appVolumes}\n${extra}`

test('mountProblems accepts the app that mounts only its own bundle', () => {
  assert.deepEqual(mountProblems(stack(bundleMount)), [])
})

test('mountProblems rejects the old whole-folder mount', () => {
  const problems = mountProblems(stack('\n      - ./state/creds:/creds:ro'))
  assert.ok(problems.some((p) => p.includes('app mounts ./state/creds, not')), problems.join('\n'))
})

test('mountProblems rejects a writable, a second and a foreign mount', () => {
  const writable = mountProblems(stack('\n      - ./state/creds/sample-app:/creds'))
  assert.ok(writable.some((p) => p.includes('writable')), writable.join('\n'))

  const second = mountProblems(stack(`${bundleMount}\n      - ./state/etc:/etc/gaia:ro`))
  assert.ok(second.some((p) => p.includes('exactly one volume')), second.join('\n'))

  for (const source of ['./state/etc', './state', '.']) {
    const other = mountProblems(stack(bundleMount, `  web:\n    volumes:\n      - ${source}:/x:ro\n`))
    assert.ok(other.some((p) => p.startsWith(`web mounts ${source},`)), other.join('\n'))
  }
})

test('the hero stack app mounts its own bundle and no other state', async () => {
  const text = await readFile(path.join(REPO_ROOT, 'deploy', 'docker', 'compose.yaml'), 'utf8')
  assert.deepEqual(mountProblems(text), [])
})

const clientPin = (goMod) => goMod.match(/github\.com\/stain-win\/gaia\/libs\/go (\S+)/)?.[1]
const GO_REFERENCE = path.join(REPO_ROOT, 'examples', 'go-service', 'go.mod')

test(
  'the sample app and the Go reference pin the same published client',
  { skip: existsSync(GO_REFERENCE) ? false : 'examples/go-service is not in this tree' },
  async () => {
    const hero = clientPin(await readFile(path.join(REPO_ROOT, 'deploy', 'docker', 'app', 'go.mod'), 'utf8'))
    assert.ok(hero, 'deploy/docker/app/go.mod names no libs/go version')
    assert.equal(hero, clientPin(await readFile(GO_REFERENCE, 'utf8')))
  }
)
