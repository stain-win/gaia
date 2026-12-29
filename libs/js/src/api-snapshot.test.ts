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

const compilerOptions = ts.parseJsonConfigFileContent(
  ts.readConfigFile(path.join(packageRoot, 'tsconfig.json'), ts.sys.readFile).config,
  ts.sys,
  packageRoot,
).options;

/** Lists what the entry files under dir export, entry by entry. */
function jsApi(dir: string, from: Entry[]): ApiSymbol[] {
  const out = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'gaia-js-dts-')));
  try {
    const build = ts.createProgram(
      from.map((e) => path.join(dir, `${e.file}.ts`)),
      { ...compilerOptions, rootDir: dir, outDir: out, emitDeclarationOnly: true },
    );
    const errors = ts.getPreEmitDiagnostics(build);
    if (errors.length > 0) {
      throw new Error(errors.map((d) => ts.flattenDiagnosticMessageText(d.messageText, '\n')).join('\n'));
    }
    build.emit();
    return declaredSymbols(out, from, fileHeaders(dir));
  } finally {
    fs.rmSync(out, { recursive: true, force: true });
  }
}

/**
 * The doc blocks that head a source file and stand apart from the code below.
 * The declaration files drop the blank line, which would make such a header
 * read as the doc comment of the first declaration.
 */
function fileHeaders(dir: string): Set<string> {
  const headers = new Set<string>();
  for (const name of fs.readdirSync(dir).filter((f) => f.endsWith('.ts'))) {
    const header = /^(\/\*\*[\s\S]*?\*\/)[ \t]*\r?\n[ \t]*\r?\n/.exec(fs.readFileSync(path.join(dir, name), 'utf8'));
    if (header) headers.add(header[1]);
  }
  return headers;
}

/** The first sentence of the last doc block before a declaration. */
function docOf(node: ts.Node, headers: Set<string>): string {
  const text = node.getSourceFile().text;
  const blocks = (ts.getLeadingCommentRanges(text, node.getFullStart()) ?? [])
    .map((range) => text.slice(range.pos, range.end))
    .filter((comment) => comment.startsWith('/**') && !headers.has(comment));
  if (blocks.length === 0) return '';
  const lines = blocks[blocks.length - 1]
    .slice(3, -2)
    .split('\n')
    .map((line) => line.replace(/^\s*\*? ?/, ''));
  const tag = lines.findIndex((line) => line.startsWith('@'));
  const paragraph = lines
    .slice(0, tag < 0 ? lines.length : tag)
    .join('\n')
    .trim()
    .split(/\n\s*\n/)[0]
    .replace(/\s+/g, ' ');
  return /^.*?[.!?](?= [A-Z`]|$)/.exec(paragraph)?.[0] ?? paragraph;
}

/** A declaration as the .d.ts file writes it, without export and declare. */
function signatureOf(node: ts.Node): string {
  return node
    .getText()
    .replace(/^(export )?(declare )?/, '')
    .replace(/;$/, '');
}

function classHead(node: ts.ClassDeclaration): string {
  const modifiers = ts.getCombinedModifierFlags(node) & ts.ModifierFlags.Abstract ? 'abstract ' : '';
  const generics = node.typeParameters ? `<${node.typeParameters.map((p) => p.getText()).join(', ')}>` : '';
  const heritage = (node.heritageClauses ?? []).map((clause) => ` ${clause.getText()}`).join('');
  return `${modifiers}class ${node.name!.text}${generics}${heritage}`;
}

/** The public members of a class by name, with all overloads of one together. */
function publicMembers(node: ts.ClassDeclaration): Map<string, { kind: string; nodes: ts.ClassElement[] }> {
  const members = new Map<string, { kind: string; nodes: ts.ClassElement[] }>();
  for (const member of node.members) {
    const hidden = ts.getCombinedModifierFlags(member) & (ts.ModifierFlags.Private | ts.ModifierFlags.Protected);
    if (hidden || (member.name && ts.isPrivateIdentifier(member.name))) continue;
    let name: string;
    let kind: string;
    if (ts.isConstructorDeclaration(member)) {
      [name, kind] = ['constructor', 'constructor'];
    } else if (ts.isMethodDeclaration(member)) {
      [name, kind] = [member.name.getText(), 'method'];
    } else if (ts.isPropertyDeclaration(member) || ts.isAccessor(member)) {
      [name, kind] = [member.name.getText(), 'property'];
    } else {
      throw new Error(`cannot write down a member of ${node.name!.text}: ${member.getText()}`);
    }
    const entry = members.get(name) ?? { kind, nodes: [] };
    entry.nodes.push(member);
    members.set(name, entry);
  }
  return members;
}

/** Reads the symbols from the declaration files under out. */
function declaredSymbols(out: string, from: Entry[], headers: Set<string>): ApiSymbol[] {
  const program = ts.createProgram(
    from.map((e) => path.join(out, `${e.file}.d.ts`)),
    { ...compilerOptions, noEmit: true },
  );
  const checker = program.getTypeChecker();
  const resolve = (s: ts.Symbol) => (s.flags & ts.SymbolFlags.Alias ? checker.getAliasedSymbol(s) : s);
  const exportsOf = (entry: Entry) => {
    const file = program.getSourceFile(path.join(out, `${entry.file}.d.ts`))!;
    return checker.getExportsOfModule(checker.getSymbolAtLocation(file)!);
  };
  const exported = new Set(from.flatMap((e) => exportsOf(e).map(resolve)));
  const ownFile = (d: ts.Declaration) => d.getSourceFile().fileName.startsWith(out);

  return from.flatMap((entry) => {
    const symbols: ApiSymbol[] = [];

    // A consumer cannot name a type that no entry exports.
    const checkTypes = (user: string, node: ts.Node): void => {
      let target: ts.Node | undefined;
      if (ts.isTypeReferenceNode(node)) target = node.typeName;
      else if (ts.isExpressionWithTypeArguments(node)) target = node.expression;
      else if (ts.isTypeQueryNode(node)) target = node.exprName;
      else if (ts.isImportTypeNode(node)) target = node.qualifier;
      const found = target && checker.getSymbolAtLocation(target);
      if (found) {
        const used = resolve(found);
        if (!(used.flags & ts.SymbolFlags.TypeParameter) && !exported.has(used) && used.declarations?.some(ownFile)) {
          throw new Error(`${user} uses ${used.name}, which ${entry.file} does not export`);
        }
      }
      ts.forEachChild(node, (child) => checkTypes(user, child));
    };

    const add = (name: string, kind: string, parent: string, nodes: ts.Node[], signature: string) => {
      const key = parent ? `${parent}.${name}` : name;
      const doc = nodes.map((n) => docOf(n, headers)).find((d) => d !== '');
      if (!doc) throw new Error(`${key} has no doc comment`);
      symbols.push({ name, kind, parent, signature, doc });
      return key;
    };

    for (const symbol of exportsOf(entry)) {
      const declarations: ts.Declaration[] = resolve(symbol).declarations ?? [];
      const [first] = declarations;
      const name = symbol.name;
      const signatures = () => declarations.map(signatureOf).join('\n');

      if (ts.isClassDeclaration(first)) {
        const key = add(name, 'class', entry.parent, [first], classHead(first));
        first.heritageClauses?.forEach((clause) => checkTypes(key, clause));
        for (const [member, { kind, nodes }] of publicMembers(first)) {
          const memberKey = add(member, kind, key, nodes, nodes.map(signatureOf).join('\n'));
          nodes.forEach((n) => checkTypes(memberKey, n));
        }
        continue;
      }
      let kind: string;
      if (ts.isInterfaceDeclaration(first)) kind = 'interface';
      else if (ts.isTypeAliasDeclaration(first)) kind = 'type';
      else if (ts.isFunctionDeclaration(first)) kind = 'function';
      else throw new Error(`cannot write down the export ${name}: ${first.getText()}`);
      const key = add(name, kind, entry.parent, declarations, signatures());
      declarations.forEach((d) => checkTypes(key, d));
    }

    const order = (a: string, b: string) => (a < b ? -1 : a > b ? 1 : 0);
    return symbols.sort((a, b) => order(a.parent, b.parent) || order(a.name, b.name));
  });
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
