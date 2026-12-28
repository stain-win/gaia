// The agent skills the docs ship (D-18, D-21), in the one order every surface
// follows: the base skill first, then the language skills. The raw URLs, the
// llms.txt lines, the checks of the served site and the files the docs image may
// read are all derived from this list.
//
// A new skill is one entry here, its .claude/skills/<name>/SKILL.md, its page
// content/skills/<name>.md, its key in content/skills/_meta.js, and one line each
// in Dockerfile.docs and its ignore file. A forgotten one fails the build or the
// docs tests.
import { access, readdir } from 'node:fs/promises'
import path from 'node:path'

/**
 * `name` is the skill's folder and the last segment of its page URL, `title` the
 * title of that page, `description` its llms.txt line. A language skill also
 * names in `example` the folder its code listings come from.
 *
 * @type {{name: string, title: string, description: string, example?: string}[]}
 */
export const SKILLS = [
  {
    name: 'consuming-gaia-secrets',
    title: 'consuming-gaia-secrets',
    description: 'Agent skill: install into .claude/skills/consuming-gaia-secrets/SKILL.md'
  },
  {
    name: 'consuming-gaia-secrets-go',
    title: 'consuming-gaia-secrets-go',
    description: 'Agent skill for a Go service, after consuming-gaia-secrets: install into .claude/skills/consuming-gaia-secrets-go/SKILL.md',
    example: 'examples/go-service'
  },
  {
    name: 'consuming-gaia-secrets-rust-actix',
    title: 'consuming-gaia-secrets-rust-actix',
    description: 'Agent skill for a Rust and Actix service, after consuming-gaia-secrets: install into .claude/skills/consuming-gaia-secrets-rust-actix/SKILL.md',
    example: 'examples/rust-actix'
  },
  {
    name: 'consuming-gaia-secrets-nextjs',
    title: 'consuming-gaia-secrets-nextjs',
    description: 'Agent skill for a Next.js app, after consuming-gaia-secrets: install into .claude/skills/consuming-gaia-secrets-nextjs/SKILL.md',
    example: 'examples/nextjs'
  }
]

// The directory names that are this list's business; others in .claude/skills
// (a developer's own) are not.
const PREFIX = 'consuming-gaia-secrets'

/** Where the skill is committed, relative to the repository root, and installed in a project. */
export const sourceOf = (skill) => `.claude/skills/${skill.name}/SKILL.md`

/** The URL of its docs page. */
export const pageUrlOf = (skill) => `/skills/${skill.name}`

/** The URL of the raw file the install command fetches. */
export const rawUrlOf = (skill) => `${pageUrlOf(skill)}/skill.md`

/** Its line in llms.txt. */
export const llmsLineOf = (skill, host) => `- [${skill.name} skill](${host}${rawUrlOf(skill)}): ${skill.description}`

/**
 * The arguments of the one curl command that installs every skill from `host`
 * (D-20): the flags, then one `-o <path> <url>` per skill in list order.
 */
export const installAllArgsOf = (skills, host) => [
  '-fsSL',
  '--fail-early',
  '--create-dirs',
  ...skills.flatMap((skill) => ['-o', sourceOf(skill), `${host}${rawUrlOf(skill)}`])
]

/** That command as the skills index states it, one line per skill. */
export function installAllCommandOf(skills, host) {
  const args = installAllArgsOf(skills, host)
  const lines = [`curl ${args.slice(0, 3).join(' ')}`]
  for (let i = 3; i < args.length; i += 3) lines.push(`  ${args.slice(i, i + 3).join(' ')}`)
  return lines.join(' \\\n')
}

/** The lines that put exactly these skills into the docs image (Dockerfile.docs and its ignore file). */
export const imageLinesOf = (skills) => ({
  dockerfile: skills.map((skill) => `COPY ${sourceOf(skill)} /src/${sourceOf(skill)}`),
  dockerignore: skills.map((skill) => `!${sourceOf(skill)}`)
})

/**
 * What is wrong between the list and the skill folders under `root`: a name
 * listed twice, a listed skill with no file, or a skill folder that is not in
 * the list. Empty when they agree.
 *
 * @param {string} root  the directory that holds .claude/
 * @returns {Promise<string[]>}
 */
export async function skillProblems(root, skills = SKILLS) {
  const problems = []
  const names = skills.map((skill) => skill.name)
  for (const name of new Set(names.filter((name, i) => names.indexOf(name) !== i))) {
    problems.push(`the agent skill ${name} is listed twice`)
  }
  for (const skill of new Map(skills.map((skill) => [skill.name, skill])).values()) {
    const file = path.join(root, sourceOf(skill))
    try {
      await access(file)
    } catch {
      problems.push(`the agent skill ${file} does not exist; the site must ship it at ${rawUrlOf(skill)}`)
    }
  }
  let entries = []
  try {
    entries = await readdir(path.join(root, '.claude', 'skills'), { withFileTypes: true })
  } catch (err) {
    if (err.code !== 'ENOENT') throw err
  }
  for (const entry of entries) {
    if (entry.isDirectory() && entry.name.startsWith(PREFIX) && !names.includes(entry.name)) {
      problems.push(`.claude/skills/${entry.name} is not in the list in apps/docs/scripts/lib/skills.mjs, so the site would not ship it`)
    }
  }
  return problems
}
