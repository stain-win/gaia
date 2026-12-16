import assert from 'node:assert/strict'
import { test } from 'node:test'
import { unescapeProse } from '../scripts/lib/agent-copy.mjs'

test('identifiers and placeholders read exactly as an agent must type them', () => {
  assert.equal(unescapeProse('Returns FAILED\\_PRECONDITION when locked.'), 'Returns FAILED_PRECONDITION when locked.')
  assert.equal(unescapeProse('Path "\\<owner\\>/\\<namespace\\>/\\<id\\>" or "common/\\*".'), 'Path "<owner>/<namespace>/<id>" or "common/*".')
  assert.equal(unescapeProse('Shape \\{client\\_name, \\[\\{id\\}\\]\\} \\& more'), 'Shape {client_name, [{id}]} & more')
  assert.equal(unescapeProse('a \\\\ b and a \\` tick'), 'a \\ b and a ` tick')
})

test('table cells: prose is unescaped, an escaped pipe stays escaped', () => {
  assert.equal(unescapeProse('| GAIA\\_PASSPHRASE\\_FILE | a \\| b |'), '| GAIA_PASSPHRASE_FILE | a \\| b |')
})

test('code is never touched', () => {
  const fenced = 'x\n```sh\necho a\\_b \\<c\\>\n```\ny\\_z\n'
  assert.equal(unescapeProse(fenced), 'x\n```sh\necho a\\_b \\<c\\>\n```\ny_z\n')
  const tilde = '~~~~\n\\_\n```\n\\_\n~~~~\n\\_ a\\_b'
  assert.equal(unescapeProse(tilde), '~~~~\n\\_\n```\n\\_\n~~~~\n\\_ a_b')
  assert.equal(unescapeProse('use `a\\_b` and ``c\\|d ` e\\_f`` then g\\_h'), 'use `a\\_b` and ``c\\|d ` e\\_f`` then g_h')
  assert.equal(unescapeProse('an unclosed ` tick then a\\_b'), 'an unclosed ` tick then a_b')
})

test('an escape that keeps a line from becoming a block marker stays', () => {
  for (const line of ['\\# not a heading', '  \\* not a bullet', '\\> not a quote', '> \\> nested', '- \\* item', '1. \\_x']) {
    assert.equal(unescapeProse(line), line)
  }
  assert.equal(unescapeProse('\\[x\\] y'), '\\[x] y')
})

test('other backslashes are left alone', () => {
  assert.equal(unescapeProse('C:\\path\\n and 1\\. and a\\#b and trailing\\'), 'C:\\path\\n and 1\\. and a\\#b and trailing\\')
})

test('idempotent on already-plain text', () => {
  const s = '# Title\n\nPlain FAILED_PRECONDITION and <x>.\n'
  assert.equal(unescapeProse(s), s)
})
