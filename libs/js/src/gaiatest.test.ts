// Starts real daemons: GAIA_BIN must name the gaia binary.

import { spawnSync } from 'child_process';
import * as fs from 'fs';
import * as net from 'net';
import * as os from 'os';
import * as path from 'path';
import { createClient } from './client';
import { GaiaTestServer, GaiaTestServerOptions } from './gaiatest';

// A skipped test in CI would hide that nothing was tested.
const withBinary = process.env.GAIA_BIN || process.env.CI ? it : it.skip;

const running: GaiaTestServer[] = [];
async function start(options?: GaiaTestServerOptions): Promise<GaiaTestServer> {
  if (!process.env.GAIA_BIN) throw new Error('GAIA_BIN is not set in CI');
  const server = await GaiaTestServer.start(options);
  running.push(server);
  return server;
}
afterEach(async () => {
  await Promise.all(running.splice(0).map((server) => server.stop()));
});

function listens(addr: string): Promise<boolean> {
  const [host, port] = addr.split(':');
  return new Promise((resolve) => {
    const socket = net.connect(Number(port), host);
    socket.once('connect', () => {
      socket.destroy();
      resolve(true);
    });
    socket.once('error', () => resolve(false));
  });
}

jest.setTimeout(60_000);

withBinary('serves the secrets', async () => {
  const secrets = {
    app: { 'db-password': 'a\nb\tc "ü😀" ' },
    common: { shared: 'for all' },
  };
  const server = await start({ secrets });
  const client = await createClient(server.clientConfig());
  try {
    expect(await client.listSecrets()).toEqual(secrets);
    expect(await client.getSecret('common', 'shared')).toBe('for all');
    await expect(client.getSecret('app', 'missing')).rejects.toThrow();
  } finally {
    await client.close();
  }
});

// The directory holds a client's files only: no CA key and no admin certificate.
withBinary('is empty and hands out only the client bundle', async () => {
  const server = await start();
  const client = await createClient(server.clientConfig());
  try {
    expect(await client.listSecrets()).toEqual({});
  } finally {
    await client.close();
  }
  expect(fs.readdirSync(server.certDir).sort()).toEqual(['ca.crt', 'gaia_client.crt', 'gaia_client.key']);
});

withBinary('stop leaves nothing behind', async () => {
  const server = await start();
  await server.stop();
  await server.stop();
  expect(fs.existsSync(server.certDir)).toBe(false);
  expect(await listens(server.addr)).toBe(false);
});

it('reports a missing binary', async () => {
  await expect(GaiaTestServer.start({ bin: '/nonexistent/gaia' })).rejects.toThrow('GAIA_BIN');
});

it('reports what the binary said', async () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'gaia-js-test-'));
  try {
    const bin = path.join(dir, 'gaia');
    fs.writeFileSync(bin, "#!/bin/sh\necho 'no such luck' >&2\nexit 3\n", { mode: 0o700 });
    await expect(GaiaTestServer.start({ bin })).rejects.toThrow('no such luck');
  } finally {
    fs.rmSync(dir, { recursive: true });
  }
});

// Package consumers, with require and with import.
it('can be imported by its published path', () => {
  const root = path.join(__dirname, '..');
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'gaia-js-test-'));
  try {
    const pkg = path.join(dir, 'node_modules', '@stain-win', 'gaia-client');
    fs.mkdirSync(path.join(pkg, 'dist'), { recursive: true });
    fs.copyFileSync(path.join(root, 'package.json'), path.join(pkg, 'package.json'));
    for (const name of ['gaiatest', 'index']) {
      fs.writeFileSync(path.join(pkg, 'dist', `${name}.js`), `exports.from = '${name}';`);
    }
    fs.mkdirSync(path.join(pkg, 'proto'));
    fs.writeFileSync(path.join(pkg, 'proto', 'gaia-client.proto'), '');
    const script = `
      const name = '@stain-win/gaia-client';
      const found = [name, name + '/gaiatest', name + '/dist/gaiatest', name + '/dist/gaiatest.js'].map((p) => require(p).from);
      require.resolve(name + '/proto/gaia-client.proto');
      require.resolve(name + '/package.json');
      import(name + '/gaiatest').then((m) => console.log(JSON.stringify([...found, m.default.from])));`;
    const run = spawnSync(process.execPath, ['-e', script], { cwd: dir, encoding: 'utf8' });
    expect(run.stderr).toBe('');
    expect(JSON.parse(run.stdout)).toEqual(['index', 'gaiatest', 'gaiatest', 'gaiatest', 'gaiatest']);
  } finally {
    fs.rmSync(dir, { recursive: true });
  }
});
