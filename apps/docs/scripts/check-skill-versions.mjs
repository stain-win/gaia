// D-17, D-18: compare the agent skills of the working tree with those of a base
// commit. A project keeps the copy of a skill it installed, and knows by the
// version whether to fetch it again. So:
//
// - a skill that is new, or had no version at the base, is at 1.0.0 or higher;
// - any changed byte needs a higher version;
// - a changed interface (lib/skill-interface.mjs) needs a higher major version;
// - a changed skill has a changelog entry for its version on its page;
// - no language skill needs a base-skill version that does not exist.
//
// There is no option and no marker that turns a rule off.
//
//   node scripts/check-skill-versions.mjs --base <git-ref>
import { execFile } from 'node:child_process'
import { readFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { promisify } from 'node:util'
import { parse as parseYaml } from 'yaml'
import { interfaceOf } from './lib/skill-interface.mjs'
import { SKILLS, sourceOf, versionsOf } from './lib/skills.mjs'

const run = promisify(execFile)
const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..', '..')
// As in check-urls.mjs: a ref from outside must not be read as an option.
const SAFE_REF = /^[A-Za-z0-9][A-Za-z0-9._/@^~-]*$/

const pageOf = (skill) => `apps/docs/content/skills/${skill.name}.md`

const git = async (root, ...args) => (await run('git', args, { cwd: root, encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 })).stdout

/** The file at `ref`, or undefined when it was not there. */
async function fileAt(root, ref, file) {
  try {
    await git(root, 'cat-file', '-e', `${ref}:${file}`)
  } catch {
    return undefined
  }
  return git(root, 'show', `${ref}:${file}`)
}

async function readOptional(file) {
  try {
    return await readFile(file, 'utf8')
  } catch (err) {
    if (err.code === 'ENOENT') return undefined
    throw err
  }
}

const VERSION = /^(\d+)\.(\d+)\.(\d+)$/
const partsOf = (version) => VERSION.exec(version).slice(1).map(Number)
const compare = (a, b) => {
  const [x, y] = [partsOf(a), partsOf(b)]
  const at = x.findIndex((n, i) => n !== y[i])
  return at === -1 ? 0 : x[at] - y[at]
}

/** `metadata.version` of a skill text, or undefined when it states no x.y.z version. */
function versionIn(text) {
  const header = /^---\r?\n([\s\S]*?)\r?\n---\r?\n/.exec(text)?.[1] ?? ''
  const version = String(parseYaml(header)?.metadata?.version)
  return VERSION.test(version) ? version : undefined
}

const hasEntry = (page, version) =>
  (page.split(/^## Changelog[ \t]*$/m)[1]?.split(/^## /m)[0] ?? '').split(/\r?\n/).includes(`### ${version}`)

function interfaceChanges(before, after) {
  const [old, now] = [new Set(interfaceOf(before)), new Set(interfaceOf(after))]
  return [...[...old].filter((n) => !now.has(n)).map((n) => `removed ${n}`), ...[...now].filter((n) => !old.has(n)).map((n) => `added ${n}`)]
}

/**
 * Check the skills under `root`, the top of a git work tree, against commit
 * `base`. Returns error strings; empty means every rule holds. Throws when
 * `base` is not a commit.
 */
export async function checkSkillVersions({ root = REPO_ROOT, base, onNotice = (m) => console.log(m) }) {
  if (!SAFE_REF.test(base ?? '')) throw new Error(`base ref ${JSON.stringify(base)} is not a plain git ref`)
  try {
    await git(root, 'rev-parse', '--verify', '--quiet', `${base}^{commit}`)
  } catch {
    throw new Error(`base ref ${base} is not a commit in this repository`)
  }

  const errors = []
  const versions = new Map()
  for (const skill of SKILLS) {
    const fail = (message) => errors.push(`${skill.name}: ${message}`)
    let current
    try {
      current = await versionsOf(root, skill)
    } catch (err) {
      fail(err.message)
      continue
    }
    versions.set(skill.name, current)

    const { version } = current
    const text = await readFile(path.join(root, sourceOf(skill)), 'utf8')
    const before = await fileAt(root, base, sourceOf(skill))
    if (text === before) continue

    const oldVersion = before === undefined ? undefined : versionIn(before)
    if (oldVersion === undefined) {
      if (compare(version, '1.0.0') < 0) fail(`has no version at ${base}, so it starts at 1.0.0 or higher, not ${version}`)
    } else {
      if (compare(version, oldVersion) <= 0) {
        fail(`changed since ${base}, so its version must be higher than ${oldVersion}; it says ${version}`)
      }
      const changes = interfaceChanges(before, text)
      const major = partsOf(oldVersion)[0]
      if (changes.length > 0 && partsOf(version)[0] <= major) {
        fail(
          `its interface changed since ${base} (${changes.join('; ')}), so it needs a new major version: ` +
            `${major + 1}.0.0 or higher, with "What broke:" and "What to do:" lines in its changelog entry`
        )
      }
    }

    const page = await readOptional(path.join(root, pageOf(skill)))
    if (page === undefined || !hasEntry(page, version)) {
      fail(`changed since ${base}, so ${pageOf(skill)} needs a "### ${version}" entry under ## Changelog`)
    }
  }

  const baseSkill = versions.get(SKILLS[0].name)
  for (const [name, { requiresBase }] of versions) {
    if (requiresBase === undefined || baseSkill === undefined) continue
    if (!VERSION.test(requiresBase) || compare(String(requiresBase), baseSkill.version) > 0) {
      errors.push(`${name}: requires-base ${requiresBase}, but ${SKILLS[0].name} is ${baseSkill.version}`)
    }
  }

  // Removing a skill takes its published URL away, which urls.manifest guards.
  const listed = new Set(SKILLS.map(sourceOf))
  for (const file of (await git(root, 'ls-tree', '-r', '--name-only', base, '--', '.claude/skills')).split('\n')) {
    if (/^\.claude\/skills\/consuming-gaia-secrets[^/]*\/SKILL\.md$/.test(file) && !listed.has(file)) {
      onNotice(`check-skill-versions: ${file} was there at ${base} and is no longer a listed skill`)
    }
  }

  // The names come from files, and the messages go to a terminal.
  return errors.map((message) => message.replace(/[\u0000-\u001f\u007f-\u009f]/g, '?'))
}

async function main() {
  const [option, base, ...rest] = process.argv.slice(2)
  if (option !== '--base' || !base || base.startsWith('-') || rest.length > 0) {
    console.error('usage: node scripts/check-skill-versions.mjs --base <git-ref>')
    process.exit(2)
  }
  const errors = await checkSkillVersions({ base })
  if (errors.length > 0) {
    for (const error of errors) console.error(`check-skill-versions: ${error}`)
    console.error(`check-skill-versions: ${errors.length} problem(s)`)
    process.exit(1)
  }
  console.log(`check-skill-versions: the ${SKILLS.length} skills keep the version rules against ${base}`)
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main().catch((err) => {
    console.error(`check-skill-versions: ${err.message}`)
    process.exit(1)
  })
}
