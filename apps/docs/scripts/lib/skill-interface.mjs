// The names a skill depends on (D-18): its own name, the `gaia` commands and the
// flags it runs, environment variables, file paths and the skills it relies on.
// An installed skill breaks its project when one of them changes, so the version
// check asks for a new major version then. A change of meaning that keeps every
// name is not seen here; a reviewer has to catch it.
//
// Names are read from code, fenced and inline. Skill names are read everywhere.
import { parse as parseYaml } from 'yaml'

// Fenced blocks in these languages are source listings. Slashes and single
// dashes in them are syntax more often than paths and flags, and they hold no
// Compose environment.
const LISTINGS = new Set(['go', 'gomod', 'rust', 'rs', 'toml', 'ts', 'tsx', 'typescript', 'js', 'jsx', 'javascript', 'proto'])

/** The fenced blocks and inline code spans of a markdown text. */
function codeOf(markdown) {
  const code = []
  let prose = []
  let block
  // An inline span may wrap with the prose around it, so it is read per paragraph.
  const endProse = () => {
    for (const paragraph of prose.join('\n').split(/\n\s*\n/)) {
      for (const [, , span] of paragraph.matchAll(/(`+)([\s\S]*?)\1/g)) code.push({ text: span.replace(/\s*\n\s*/g, ' '), listing: false })
    }
    prose = []
  }
  for (const line of markdown.split(/\r?\n/)) {
    const fence = /^\s*(`{3,}|~{3,})\s*([^\s`]*)/.exec(line)
    if (block) {
      if (fence && fence[2] === '' && fence[1].startsWith(block.fence)) {
        code.push({ text: block.lines.join('\n'), listing: LISTINGS.has(block.lang) })
        block = undefined
      } else block.lines.push(line)
    } else if (fence) {
      endProse()
      block = { fence: fence[1], lang: fence[2].toLowerCase(), lines: [] }
    } else prose.push(line)
  }
  if (block) code.push({ text: block.lines.join('\n'), listing: LISTINGS.has(block.lang) })
  endProse()
  return code
}

// `gaia <command> [<subcommand>]`, also as the arguments of the admin container
// (`docker compose run --rm admin <command>`). The command tree has two levels.
const WORD = String.raw`[a-z][a-z-]*(?![\w./:=@-])`
const COMMAND = new RegExp(
  String.raw`(?:(?<![\w/~-])(?:\./)?gaia|\brun[ \t]+(?:--?[\w-]+[ \t]+)*admin)[ \t]+(?!gaia\b)(${WORD}(?:[ \t]+${WORD})?)`,
  'g'
)
const LONG_FLAG = /(?<![\w-])--[a-z][a-z0-9-]*/g
const SHORT_FLAG = /(?<=^|[ \t[])-[A-Za-z]+(?=$|[ \t\]=])/gm
const DOLLAR_VARIABLE = /\$\{?([A-Z][A-Z0-9_]*)/g
const ASSIGNED_VARIABLE = /(?<![\w.$-])([A-Z][A-Z0-9_]*)=(?!=)/g
// An entry under `environment:`, as a Compose service states its variables.
const ENVIRONMENT_KEY = /^([ \t]*)(?:environment|env):[ \t]*$/
const ENVIRONMENT_ENTRY = /^[ \t]*(?:- )?([A-Z][A-Z0-9_]+):(?=[ \t]|$)/

/**
 * The `NAME: value` entries of every `environment:` block. Elsewhere a capital
 * word with a colon is as likely a gRPC code in a message.
 */
function environmentKeysOf(text) {
  const keys = []
  let depth
  for (const line of text.split(/\r?\n/)) {
    const opened = ENVIRONMENT_KEY.exec(line)
    if (opened) depth = opened[1].length
    else if (depth !== undefined && line.trim() !== '') {
      const indent = line.length - line.trimStart().length
      // A list may stand at the depth of its key.
      if (indent < depth || (indent === depth && !line.trimStart().startsWith('- '))) depth = undefined
      else {
        const entry = ENVIRONMENT_ENTRY.exec(line)
        if (entry) keys.push(entry[1])
      }
    }
  }
  return keys
}

const URL_TEXT = /[a-z][a-z0-9+.-]*:\/\/[^\s"'`)]*/gi
const EXTENSIONS = 'conf|crt|env|go|gz|js|json|key|lock|md|mjs|mod|pem|proto|rs|service|sh|sum|toml|ts|tsx|txt|yaml|yml'
const PATHS = [
  /^(?:~|\.{1,2})?\/(?!\/)/, // absolute, or from the home or the current folder
  /^[\w.$~*-]+(?:\/[\w.$*@-]+)+$/, // relative, with a folder
  new RegExp(String.raw`^[\w*-][\w.*-]*\.(?:${EXTENSIONS})$`), // a bare file name
  /^\.(?:env(?:\.[\w-]+)?|gitignore|dockerignore)$/,
  /^Dockerfile(?:\.[\w-]+)?$/
]

function pathsOf(text) {
  return text
    .replace(URL_TEXT, ' ')
    .replace(/<\/[a-z][a-z0-9]*>/gi, ' ') // the closing tag of expected HTML
    .split(/[\s"'`,;()[\]{}<>=|&:]+/)
    .map((token) => token.replace(/(?<=.)[./]+$/, ''))
    .filter((token) => /[a-z]/i.test(token) && PATHS.some((shape) => shape.test(token)))
}

/**
 * The interface of a skill, from the text of its file: one sorted entry
 * `<kind> <name>` per name, each once.
 *
 * @param {string} text  the whole SKILL.md, header included
 * @returns {string[]}
 */
export function interfaceOf(text) {
  const [, header = '', body = text] = /^---\r?\n([\s\S]*?)\r?\n---\r?\n([\s\S]*)$/.exec(text) ?? []
  const names = new Set()
  const add = (kind, name) => names.add(`${kind} ${name}`)

  const name = parseYaml(header)?.name
  if (name !== undefined) add('name', name)
  for (const [skill] of text.matchAll(/consuming-gaia-secrets(?:-[a-z0-9]+)*/g)) add('skill', skill)

  for (const { text: raw, listing } of codeOf(body)) {
    const code = raw.replace(/\\\r?\n[ \t]*/g, ' ')
    for (const [, words] of code.matchAll(COMMAND)) add('command', `gaia ${words.split(/[ \t]+/).join(' ')}`)
    for (const [flag] of code.matchAll(LONG_FLAG)) add('flag', flag)
    for (const [, variable] of code.matchAll(DOLLAR_VARIABLE)) add('variable', variable)
    for (const [, variable] of code.matchAll(ASSIGNED_VARIABLE)) add('variable', variable)
    if (listing) continue
    for (const variable of environmentKeysOf(code)) add('variable', variable)
    for (const [flag] of code.matchAll(SHORT_FLAG)) add('flag', flag)
    for (const file of pathsOf(code)) add('path', file)
  }
  return [...names].sort()
}
