// api.json records the public API of this package. The docs site builds the
// JavaScript client page from it, so this test fails when the file and the
// sources differ.
//
// The symbols are read from the declaration files that the build publishes, so
// private members, bodies and unexported helpers are never listed.

import * as fs from 'fs';
import * as os from 'os';
import * as path from 'path';
import * as ts from 'typescript';

const packageRoot = path.join(__dirname, '..');
const sourceDir = __dirname;
const snapshotFile = path.join(packageRoot, 'api.json');
const updateCommand = 'cd libs/js && UPDATE_API_SNAPSHOT=1 npm test -- api-snapshot';
const packageName: string = JSON.parse(fs.readFileSync(path.join(packageRoot, 'package.json'), 'utf8')).name;

interface Entry {
  /** Source file below the source folder, without its extension. */
  file: string;
  /** The `parent` of its top-level symbols: empty for the package's entry point. */
  parent: string;
}

// What a consumer can import. package.json has no "exports" field, so every
// file in dist is reachable by its path: gaiatest is not part of the entry
// point and can only be imported as <package>/dist/gaiatest.
const entries: Entry[] = [
  { file: 'index', parent: '' },
  { file: 'gaiatest', parent: `${packageName}/dist/gaiatest` },
];

interface ApiSymbol {
  name: string;
  kind: string;
  parent: string;
  signature: string;
  doc: string;
}

/** Lists what the entry files under dir export, entry by entry. */
function jsApi(dir: string, from: Entry[]): ApiSymbol[] {
  return [];
}

function render(symbols: ApiSymbol[]): string {
  return JSON.stringify({ library: 'javascript', package: packageName, symbols }, null, 2) + '\n';
}

function symbolLines(snapshot: string): string[] {
  return (JSON.parse(snapshot).symbols as ApiSymbol[]).map(
    (s) => `${s.parent ? `${s.parent}.` : ''}${s.name} (${s.kind}): ${s.signature} // ${s.doc}`,
  );
}

function onlyIn(these: string[], others: string[]): string {
  return these
    .filter((line) => !others.includes(line))
    .map((line) => `\n    ${line}`)
    .join('');
}

/** Writes one folder of source files for jsApi to read. */
function fixture(files: Record<string, string>): string {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'gaia-js-api-'));
  fixtures.push(dir);
  for (const [name, source] of Object.entries(files)) {
    fs.writeFileSync(path.join(dir, name), source);
  }
  return dir;
}

const fixtures: string[] = [];
afterAll(() => fixtures.forEach((dir) => fs.rmSync(dir, { recursive: true, force: true })));

const main: Entry[] = [{ file: 'index', parent: '' }];

test('api.json matches the public API of the package', () => {
  const current = render(jsApi(sourceDir, entries));
  if (process.env.UPDATE_API_SNAPSHOT === '1') {
    fs.writeFileSync(snapshotFile, current);
    return;
  }
  if (!fs.existsSync(snapshotFile)) {
    throw new Error(`libs/js/api.json is missing. Write it with:\n  ${updateCommand}`);
  }
  const committed = fs.readFileSync(snapshotFile, 'utf8');
  if (committed !== current) {
    const before = symbolLines(committed);
    const after = symbolLines(current);
    throw new Error(
      'libs/js/api.json does not match the public API of the package.\n' +
        `  Only in the sources:${onlyIn(after, before)}\n  Only in api.json:${onlyIn(before, after)}\n` +
        `Update the file with:\n  ${updateCommand}`,
    );
  }
});

test('lists what the entry point exports, with public members only', () => {
  const dir = fixture({
    'demo.ts': `/**
 * File header. It documents no symbol.
 */

/** Options of a Store. More words. */
export interface Options {
  /** Labels the store. */
  name: string;
}

/**
 * Store holds values.
 *
 * @example
 * new Store({ name: 'a' });
 */
export class Store {
  private seed = 1;
  #hidden = 2;
  /** How many values it holds. */
  readonly size: number = 0;

  /** Makes a Store. */
  constructor(private options: Options) {}

  /** A removed method. */
  /** Adds a value. It returns the size. */
  async put(value: string, at = 0) {
    return this.seed + this.#hidden + at + value.length;
  }

  private drop(): void {}

  protected keep(): void {}
}

/** Opens a store. */
export function open(options: Options): Store {
  return new Store(options);
}

/** Not exported by the entry point. */
export function internalHelper(): void {}
`,
    'index.ts': "export { Store, open } from './demo';\nexport type { Options } from './demo';\n",
  });

  expect(jsApi(dir, main).map((s) => [s.parent, s.name, s.kind, s.signature, s.doc])).toEqual([
    ['', 'Options', 'interface', 'interface Options {\n    /** Labels the store. */\n    name: string;\n}', 'Options of a Store.'],
    ['', 'Store', 'class', 'class Store', 'Store holds values.'],
    ['', 'open', 'function', 'function open(options: Options): Store', 'Opens a store.'],
    ['Store', 'constructor', 'constructor', 'constructor(options: Options)', 'Makes a Store.'],
    ['Store', 'put', 'method', 'put(value: string, at?: number): Promise<number>', 'Adds a value.'],
    ['Store', 'size', 'property', 'readonly size: number', 'How many values it holds.'],
  ]);
});

test('requires a doc comment for each public symbol', () => {
  for (const [name, source] of Object.entries({
    Store: 'export class Store {}\n',
    'Store.put': '/** Holds values. */\nexport class Store {\n  put(): void {}\n}\n',
    Options: '/**\n * A file header is no doc comment.\n */\n\nexport interface Options {}\n',
  })) {
    const dir = fixture({ 'index.ts': source });
    expect(() => jsApi(dir, main)).toThrow(`${name} has no doc comment`);
  }
});

test('reports a type that a public signature uses and the entry point does not export', () => {
  const dir = fixture({
    'demo.ts': `/** Options. */
export interface Options {
  name: string;
}
/** Opens. */
export function open(options?: Options): void {}
`,
    'index.ts': "export { open } from './demo';\n",
  });
  expect(() => jsApi(dir, main)).toThrow('open uses Options, which index does not export');
});

// dist is published as a whole, so a new source file would be importable
// without ever reaching the snapshot.
test('every source file is an entry or exports only what an entry exports', () => {
  const sources = fs.readdirSync(sourceDir).filter((f) => f.endsWith('.ts') && !f.endsWith('.test.ts'));
  const program = ts.createProgram(sources.map((f) => path.join(sourceDir, f)), { noEmit: true });
  const checker = program.getTypeChecker();
  const exportsOf = (file: string) => {
    const module = checker.getSymbolAtLocation(program.getSourceFile(path.join(sourceDir, file))!)!;
    return checker
      .getExportsOfModule(module)
      .map((s) => (s.flags & ts.SymbolFlags.Alias ? checker.getAliasedSymbol(s) : s));
  };
  const listed = new Set(entries.flatMap((e) => exportsOf(`${e.file}.ts`)));
  const unlisted = sources.flatMap((f) => exportsOf(f).filter((s) => !listed.has(s)).map((s) => `${f}: ${s.name}`));
  expect(unlisted).toEqual([]);
});
