// The files of one reference integration (examples/<name>), as a fresh clone of
// this checkout would hold them: tracked files plus files not yet committed, and
// nothing that is ignored (no build output, no dependency folder).
import { spawnSync } from 'node:child_process'
import { existsSync } from 'node:fs'
import path from 'node:path'

const EXAMPLE_NAME = /^[a-z0-9-]+$/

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
  const listed = spawnSync(
    'git',
    ['ls-files', '-z', '--cached', '--others', '--exclude-standard', '--', `examples/${name}`],
    { cwd: repoRoot, encoding: 'utf8' }
  )
  if (listed.error || listed.status !== 0) {
    const why = (listed.error?.message ?? listed.stderr).trim()
    throw new Error(`example ${name}: git ls-files failed: ${why}`)
  }
  // A file deleted from disk but still in the index is not part of the example.
  const files = listed.stdout
    .split('\0')
    .filter((f) => f.startsWith(prefix) && existsSync(path.join(repoRoot, f)))
    .map((f) => f.slice(prefix.length))
  if (!files.includes('compose.gaia.yaml')) {
    throw new Error(`example ${name}: ${prefix}compose.gaia.yaml is not one of its files; there is no such reference integration`)
  }
  return [...new Set(files)].sort()
}
