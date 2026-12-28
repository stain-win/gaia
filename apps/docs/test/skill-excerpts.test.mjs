// A language skill teaches code (D-18, D-22): every listing in it is a verbatim,
// contiguous excerpt of a file of its example, and it holds none of the steps
// the base skill owns.
import assert from 'node:assert/strict'
import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'
import * as excerpts from '../scripts/lib/skill-excerpts.mjs'
import { SKILLS, sourceOf } from '../scripts/lib/skills.mjs'

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..', '..')
const languageSkills = SKILLS.filter((skill) => skill.example)

const MAIN = `package main

func main() {
\tvalue, err := fetch()
\tif err != nil {
\t\treturn
\t}

\tuse(value)
}
`

// A repository with one example, one other example and one file outside examples/.
async function repo(t) {
  const root = await mkdtemp(path.join(tmpdir(), 'gaia-excerpt-'))
  t.after(() => rm(root, { recursive: true, force: true }))
  for (const [rel, text] of [['examples/demo/main.go', MAIN], ['examples/other/main.go', MAIN], ['libs/main.go', MAIN]]) {
    await mkdir(path.join(root, path.dirname(rel)), { recursive: true })
    await writeFile(path.join(root, rel), text, 'utf8')
  }
  return root
}

const listing = (code, mark = 'file=examples/demo/main.go', lang = 'go') => `\`\`\`${lang} ${mark}\n${code}\n\`\`\`\n`
const command = '```sh\ncd ~\n# Requires: none\ntrue\n```\n\n```text\nok\n```\n'
const INNER = 'value, err := fetch()\nif err != nil {\n\treturn\n}'

const problemsOf = async (t, markdown) =>
  excerpts.excerptProblems(markdown, { name: 'SKILL.md', example: 'examples/demo', repoRoot: await repo(t) })

test('an excerpt of consecutive lines passes, whatever common indentation the listing removed', async (t) => {
  for (const code of [MAIN.trimEnd(), INNER, INNER.replace(/^/gm, '\t'), INNER.replace(/^/gm, '  '), '}\n\n\tuse(value)']) {
    assert.deepEqual(await problemsOf(t, listing(code)), [], code)
  }
})

test('a changed character, two joined parts, a missing file, a path outside the example and no mark each fail', async (t) => {
  for (const [markdown, wanted] of [
    [listing(INNER.replace('err != nil', 'err == nil')), /not consecutive lines of examples\/demo\/main\.go/],
    [listing('value, err := fetch()\nuse(value)'), /not consecutive lines/],
    // relative indentation is part of the excerpt
    [listing(INNER.replace('\treturn', 'return')), /not consecutive lines/],
    [listing(INNER, 'file=examples/demo/gone.go'), /examples\/demo\/gone\.go does not exist/],
    [listing(INNER, 'file=libs/main.go'), /must be a file under examples\/demo\//],
    [listing(INNER, 'file=examples/other/main.go'), /must be a file under examples\/demo\//],
    [listing(INNER, 'file=examples/demo/../../libs/main.go'), /must be a file under examples\/demo\//],
    [listing(INNER, ''), /has no file= mark/],
    [listing(INNER, 'file=examples/demo/main.go extra'), /has no file= mark/],
    [`\`\`\`\n${INNER}\n\`\`\`\n`, /has no file= mark/],
    [listing(''), /is empty/]
  ]) {
    const problems = await problemsOf(t, markdown)
    assert.equal(problems.length, 1, `${markdown}\n${problems.join('\n')}`)
    assert.match(problems[0], wanted)
  }
  assert.deepEqual(await problemsOf(t, '```sh\nanything\n```\n\n```text\nanything\n```\n'), [], 'sh and text are not listings')
})

test('a language skill with registration, policy or volume steps, no command block or no listing fails', async (t) => {
  const root = await repo(t)
  const check = (markdown) => excerpts.languageSkillProblems(markdown, { name: 'SKILL.md', example: 'examples/demo', repoRoot: root })
  const good = `Never run a printed \`gaia clients register\` command.\n\n${command}\n${listing(INNER)}`
  assert.deepEqual(await check(good), [])
  const sh = (code) => `\`\`\`sh\ncd ~\n# Requires: none\n${code}\n\`\`\`\n`
  for (const [extra, wanted] of [
    [sh('docker compose run --rm admin clients register my-service -o /creds/my-service'), /registration/],
    [sh('docker compose run --rm admin \\\n  clients register my-service'), /registration/],
    ['Run `gaia clients register my-service` first.\n', /registration/],
    [sh('docker compose run --rm admin secrets import /seed/x.json'), /registration/],
    [sh('docker compose run --rm admin policy set my-service /seed/p.json'), /policy/],
    [sh("cat > p.json <<'EOF'\n{\"rules\": [{\"capabilities\": [\"read\"]}]}\nEOF"), /policy/],
    [sh("cat > compose.my-service.yaml <<'EOF'\nservices: {}\nEOF"), /certificate volume/],
    [sh('docker run -v "$PWD/state/creds/my-service:/creds" x'), /certificate volume/],
    ['```text\n    volumes:\n      - ./bundle:/creds\n```\n', /certificate volume/]
  ]) {
    const problems = await check(`${good}\n${extra}`)
    assert.ok(problems.some((p) => wanted.test(p)), `${extra}\n${problems.join('\n')}`)
  }
  assert.match((await check(listing(INNER))).join('\n'), /no command block/)
  assert.match((await check(command)).join('\n'), /no code listing/)
})

test('every listed language skill passes, and there is at least one', async () => {
  assert.ok(languageSkills.length > 0, 'no language skill is listed')
  for (const skill of languageSkills) {
    const markdown = await readFile(path.join(repoRoot, sourceOf(skill)), 'utf8')
    assert.ok(excerpts.listingsOf(markdown).length > 0, skill.name)
    assert.deepEqual(await excerpts.languageSkillProblems(markdown, { name: skill.name, example: skill.example, repoRoot }), [])
  }
})

test('a hand-edited listing in a committed language skill fails', async () => {
  assert.ok(languageSkills.length > 0, 'no language skill is listed')
  for (const skill of languageSkills) {
    const markdown = await readFile(path.join(repoRoot, sourceOf(skill)), 'utf8')
    for (const { code } of excerpts.listingsOf(markdown)) {
      const edited = markdown.replace(code, () => `${code}x`)
      assert.notEqual(edited, markdown)
      const problems = await excerpts.excerptProblems(edited, { name: skill.name, example: skill.example, repoRoot })
      assert.equal(problems.length, 1, `${code}\n${problems.join('\n')}`)
    }
  }
})
