// The agent skills the docs ship (D-18, D-21), in the one order every surface
// follows: the base skill first, then the language skills. The raw URLs, the
// llms.txt lines, the checks of the served site and the files the docs image may
// read are all derived from this list. A skill's version is not in the list: the
// header of its file is the one place where it is written.
//
// A new skill is one entry here, its .claude/skills/<name>/SKILL.md, its page
// content/skills/<name>.md, its key in content/skills/_meta.js, and one line each
// in Dockerfile.docs and its ignore file. A forgotten one fails the build or the
// docs tests.
import { access, readdir, readFile } from 'node:fs/promises'
import path from 'node:path'
import { parse as parseYaml } from 'yaml'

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

/**
 * The versions in the header of the skill file under `root`: `metadata.version`,
 * and for a language skill `metadata.requires-base`, the lowest base-skill
 * version it works with. The version must stand as `  version: "x.y.z"`, because
 * the compare command of the skills index reads that line.
 *
 * @returns {Promise<{version: string, requiresBase?: string}>}
 */
export async function versionsOf(root, skill) {
  const file = path.join(root, sourceOf(skill))
  const header = /^---\n([\s\S]*?)\n---\n/.exec(await readFile(file, 'utf8'))?.[1] ?? ''
  const { version, 'requires-base': requiresBase } = parseYaml(header)?.metadata ?? {}
  if (!/^\d+\.\d+\.\d+$/.test(version) || !header.split('\n').includes(`  version: "${version}"`)) {
    throw new Error(`${file}: the header needs metadata.version as a quoted x.y.z string`)
  }
  return { version, requiresBase }
}

/** Its line in llms.txt, from a skill with its version. */
export const llmsLineOf = (skill, host) =>
  `- [${skill.name} skill](${host}${rawUrlOf(skill)}): ${skill.description} (version ${skill.version})`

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

/** The version sentences of a skill's page and of its item on the skills index. */
export const versionSentencesOf = (skill) =>
  `Version ${skill.version}.` +
  (skill.requiresBase ? ` Needs ${SKILLS[0].name} ${skill.requiresBase} or later.` : '')

/**
 * The one command on the skills index that compares each installed skill with
 * the copy published at `host`. It runs in sh, bash and zsh, so it uses no
 * comment, no `!` and no variable that zsh reserves. It only reads: of a
 * published copy it keeps the version line of the header, only when that is
 * x.y.z, and it runs nothing of it. It runs in a subshell, so that its exit does
 * not close the shell it was pasted into.
 */
export function compareCommandOf(skills, host) {
  const each = { name: '$name' }
  return [
    '(failed=0',
    'version() {',
    String.raw`  awk '{ sub(/\r$/, "") }`,
    '    NR == 1 && $0 != "---" || NR > 1 && $0 == "---" { exit }',
    String.raw`    /^  version: "[0-9]+\.[0-9]+\.[0-9]+"$/ { gsub(/[^0-9.]/, ""); print; exit }'`,
    '}',
    `for name in ${skills.map((skill) => skill.name).join(' ')}; do`,
    `  file=${sourceOf(each)} installed=missing published=`,
    '  if [ -f "$file" ]; then installed=$(version < "$file"); fi',
    `  if copy=$(curl -fsSL ${host}${rawUrlOf(each)}); then published=$(printf '%s\\n' "$copy" | version); fi`,
    '  [ "$published" ] || failed=1',
    '  echo "$name installed=${installed:-none} published=${published:-unknown}"',
    'done',
    'exit "$failed")'
  ].join('\n')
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
