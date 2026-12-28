// The client waiver (D-24, D-29) as pure functions. The rules are stated for
// whoever adds an entry in data/client-waiver.yaml; this module enforces them.
// It does no I/O. A `chain` is the runner's list of `{ name, spec }`, the spec
// under test last; a `pins` object maps each known language to the exact
// published version the examples require.

const ENTRY_KEYS = ['lang', 'version', 'expected_failure', 'reason']
// A shorter fragment, such as `error`, is in almost any failing output.
const MIN_MESSAGE = 12

/**
 * @param {unknown} parsed            the parsed waiver file
 * @param {Record<string, string>} pins
 * @returns {{lang: string, version: string, expected_failure: string, reason: string}[]}
 * @throws on the first entry that breaks a rule
 */
export function validateWaivers(parsed, pins) {
  const isMap = (v) => v !== null && typeof v === 'object' && !Array.isArray(v)
  if (!isMap(parsed) || Object.keys(parsed).join() !== 'waivers' || !Array.isArray(parsed.waivers)) {
    throw new Error('the waiver file must hold exactly one key, waivers, with a list')
  }
  const seen = new Set()
  for (const [i, entry] of parsed.waivers.entries()) {
    const where = `waiver ${i + 1}`
    if (!isMap(entry)) throw new Error(`${where} must be a mapping of ${ENTRY_KEYS.join(', ')}`)
    for (const key of Object.keys(entry)) {
      if (!ENTRY_KEYS.includes(key)) throw new Error(`${where}: unknown key ${JSON.stringify(key)}`)
    }
    for (const key of ENTRY_KEYS) {
      if (typeof entry[key] !== 'string' || entry[key].trim() === '') {
        throw new Error(`${where}: ${key} must be a non-empty string`)
      }
    }
    const { lang, version } = entry
    if (!Object.hasOwn(pins, lang)) {
      throw new Error(`${where}: unknown language ${JSON.stringify(lang)} (known: ${Object.keys(pins).join(', ')})`)
    }
    if (seen.has(lang)) throw new Error(`${where}: two waivers for ${lang}; a language has one`)
    seen.add(lang)
    if (version !== pins[lang]) {
      throw new Error(
        `${where}: the ${lang} waiver names version ${JSON.stringify(version)}, but the pinned version is ${pins[lang]}; ` +
          'a waiver goes with the change that moves the pin'
      )
    }
    if (entry.expected_failure.trim().length < MIN_MESSAGE) {
      throw new Error(`${where}: expected_failure must be at least ${MIN_MESSAGE} characters of the failing output`)
    }
  }
  return parsed.waivers
}

const entryFor = (waivers, { spec }) => (spec.client ? waivers.find((w) => w.lang === spec.client.lang) : undefined)

/**
 * The one place that decides the hero switch (D-29): the prerequisite projects
 * whose own language has an entry. Never the spec under test.
 *
 * @param {{name: string, spec: object}[]} chain
 * @param {{lang: string}[]} waivers  validated entries
 * @returns {string[]} spec names
 */
export function prerequisiteSwitches(chain, waivers) {
  return chain
    .slice(0, -1)
    .filter((link) => entryFor(waivers, link))
    .map((link) => link.name)
}

/**
 * The verdict of a finished run. A run against libs/ keeps its own result, and
 * so does a run whose tested spec has no entry. With an entry, the run with the
 * published client must fail, in a block of the tested page that exits with an
 * error, with the stated message in that block's output. A block that runs out
 * of time, is killed or prints the wrong output is not waived.
 *
 * @param {{name: string, spec: object}[]} chain
 * @param {object[]} waivers  validated entries
 * @param {{localLibs: boolean, result: {ok: boolean, reason: string, spec?: string, output?: string, exited?: boolean}}} run
 * @returns {{ok: boolean, reason: string, note?: string}} `note` explains a waived pass
 */
export function judgeRun(chain, waivers, { localLibs, result }) {
  const tested = chain[chain.length - 1]
  const entry = entryFor(waivers, tested)
  if (localLibs || !entry) return result
  if (result.ok) {
    return {
      ok: false,
      reason:
        `the waiver is no longer needed; remove it: the ${entry.lang} entry in data/client-waiver.yaml expects ` +
        `the published client ${entry.version} to fail, and the run passed`
    }
  }
  if (result.spec !== tested.name) {
    return { ok: false, reason: `${result.reason} (not waived: the failure is not in a block of ${tested.name})` }
  }
  if (!result.exited) {
    return { ok: false, reason: `${result.reason} (not waived: the block did not exit with an error)` }
  }
  if (!result.output.includes(entry.expected_failure)) {
    return {
      ok: false,
      reason: `${result.reason} (not waived: the output of the failing block does not contain ${JSON.stringify(entry.expected_failure)})`
    }
  }
  return {
    ok: true,
    reason: '',
    note: `waived for ${entry.lang} ${entry.version}: ${entry.reason}. It failed as the waiver expects: ${result.reason}`
  }
}
