// The files of one reference integration (examples/<name>), as a fresh clone of
// this checkout would hold them: tracked files plus files not yet committed, and
// nothing that is ignored (no build output, no dependency folder).
import { spawnSync } from 'node:child_process'
import { existsSync } from 'node:fs'
import path from 'node:path'

const EXAMPLE_NAME = /^[a-z0-9-]+$/

/**
 * The files under `dir` of this checkout: tracked, or not yet committed and not
 * ignored, and still on disk.
 *
 * @param {string} dir       a repository-relative directory
 * @param {string} repoRoot  the repository's root directory
 * @returns {string[]} paths relative to `dir`, sorted
 */
export function repoFiles(dir, repoRoot) {
  const prefix = `${dir}/`
  const listed = spawnSync(
    'git',
    ['ls-files', '-z', '--cached', '--others', '--exclude-standard', '--', dir],
    { cwd: repoRoot, encoding: 'utf8' }
  )
  if (listed.error || listed.status !== 0) {
    throw new Error(`git ls-files ${dir} failed: ${(listed.error?.message ?? listed.stderr).trim()}`)
  }
  // A file deleted from disk but still in the index is not there to copy.
  const files = listed.stdout
    .split('\0')
    .filter((f) => f.startsWith(prefix) && existsSync(path.join(repoRoot, f)))
    .map((f) => f.slice(prefix.length))
  return [...new Set(files)].sort()
}

/**
 * @param {string} name      the folder name under examples/
 * @param {string} repoRoot  the repository's root directory
 * @returns {string[]} paths relative to examples/<name>, sorted
 * @throws when the name is malformed or examples/<name>/compose.gaia.yaml is
 *         not one of the files
 */
export function exampleFiles(name, repoRoot) {
  if (!EXAMPLE_NAME.test(name)) {
    throw new Error(`example ${JSON.stringify(name)}: the name must match ^[a-z0-9-]+$`)
  }
  const prefix = `examples/${name}/`
  const files = repoFiles(`examples/${name}`, repoRoot)
  if (!files.includes('compose.gaia.yaml')) {
    throw new Error(`example ${name}: ${prefix}compose.gaia.yaml is not one of its files; there is no such reference integration`)
  }
  return files
}
