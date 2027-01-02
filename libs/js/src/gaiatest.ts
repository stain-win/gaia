/**
 * gaiatest starts a real, temporary Gaia daemon for integration tests.
 *
 * ```ts
 * import { createClient } from '@stain-win/gaia-client';
 * import { GaiaTestServer } from '@stain-win/gaia-client/gaiatest';
 *
 * describe('my feature', () => {
 *   let server: GaiaTestServer;
 *
 *   beforeAll(async () => {
 *     server = await GaiaTestServer.start({ secrets: { app: { 'db-password': 'test' } } });
 *   });
 *
 *   afterAll(() => server.stop());
 *
 *   it('can read a secret', async () => {
 *     const client = await createClient(server.clientConfig());
 *     expect(await client.getSecret('app', 'db-password')).toBe('test');
 *     await client.close();
 *   });
 * });
 * ```
 *
 * The `gaia` binary must be in PATH or named by the GAIA_BIN environment
 * variable. The daemon runs in unsafe mode: never give it a real secret.
 */

import { ChildProcess, execFile, spawn } from 'child_process';
import * as fs from 'fs';
import * as net from 'net';
import * as os from 'os';
import * as path from 'path';
import { promisify } from 'util';
import type { GaiaClientConfig, SecretsMap } from './client';

// The registered client whose certificate tests connect with. The daemon
// reserves gaia_client, the name of the certificate files.
const clientName = 'gaiatest';
// Both the client and the namespace of the shared secrets.
const commonName = 'common';
// The last line that `gaia dev` prints when it is unlocked.
const readyLine = 'Press Ctrl+C to stop.';
const startTimeout = 30_000;
const stopTimeout = 5_000;

/** Options of GaiaTestServer.start. */
export interface GaiaTestServerOptions {
  /** Path of the Gaia executable. Defaults to GAIA_BIN env var or PATH lookup. */
  bin?: string;
  /** Master passphrase for the temporary daemon. Defaults to 'gaiatest-dev'. */
  passphrase?: string;
  /**
   * Secrets to store before start returns, as namespace, name and value.
   * The namespace 'common' holds the secrets shared by all clients.
   */
  secrets?: SecretsMap;
}

/** A temporary Gaia daemon process for use in tests. */
export class GaiaTestServer {
  private stopping?: Promise<void>;

  private constructor(
    /** gRPC address of the running daemon, e.g. "127.0.0.1:50123". */
    readonly addr: string,
    /**
     * Directory containing ca.crt, gaia_client.crt, gaia_client.key.
     * They belong to a registered client, not to an administrator.
     */
    readonly certDir: string,
    private readonly daemon: Daemon,
  ) {}

  /**
   * Start a temporary Gaia daemon. It is unlocked and holds the secrets of the
   * options when the promise resolves. If it does not start, the error holds
   * its output.
   */
  static async start(options: GaiaTestServerOptions = {}): Promise<GaiaTestServer> {
    const bin = options.bin || process.env.GAIA_BIN || 'gaia';
    // Only the owner can open this directory.
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'gaiatest-'));
    const daemon = new Daemon(dir);
    try {
      const addr = await freeAddr();
      const config = path.join(dir, 'config.yaml');
      // JSON is YAML too.
      writePrivate(config, JSON.stringify({ daemon: { listen_addr: addr } }));
      const daemonDir = path.join(dir, 'daemon');
      await daemon.start(bin, ['--config', config, 'dev', '--dir', daemonDir], options.passphrase ?? 'gaiatest-dev');

      const run = (...args: string[]) => runGaia(bin, ['--config', path.join(daemonDir, 'gaia-config.yaml'), ...args]);
      const certDir = path.join(dir, 'client');
      await run('clients', 'register', clientName, '--output-dir', certDir);
      for (const ext of ['.crt', '.key']) {
        fs.renameSync(path.join(certDir, clientName + ext), path.join(certDir, 'gaia_client' + ext));
      }
      if (options.secrets && Object.keys(options.secrets).length > 0) {
        const file = path.join(dir, 'secrets.json');
        writePrivate(file, JSON.stringify(byClient(options.secrets)));
        try {
          await run('secrets', 'import', file);
        } finally {
          fs.rmSync(file, { force: true });
        }
      }
      return new GaiaTestServer(addr, certDir, daemon);
    } catch (err) {
      await daemon.stop();
      throw err;
    }
  }

  /** Returns what createClient needs to connect to the daemon. */
  clientConfig(): GaiaClientConfig {
    return {
      address: this.addr,
      caCertFile: path.join(this.certDir, 'ca.crt'),
      clientCertFile: path.join(this.certDir, 'gaia_client.crt'),
      clientKeyFile: path.join(this.certDir, 'gaia_client.key'),
      // Node.js 26 refuses an IP address as the name to check the certificate for.
      hostOverride: 'localhost',
    };
  }

  /**
   * Stop the daemon and remove its files, private keys included.
   * Calling it again does nothing.
   */
  stop(): Promise<void> {
    this.stopping ??= this.daemon.stop();
    return this.stopping;
  }
}

/** The daemon process and the directory with all its files. */
class Daemon {
  private child?: ChildProcess;
  private exited: Promise<void> = Promise.resolve();
  private failure?: NodeJS.ErrnoException;
  private ended = false;
  private guard?: ChildProcess;

  constructor(private readonly dir: string) {}

  async start(bin: string, args: string[], passphrase: string): Promise<void> {
    const logFile = path.join(this.dir, 'daemon.log');
    const log = fs.openSync(logFile, 'a', 0o600);
    try {
      const child = spawn(bin, args, {
        env: { ...cleanEnv(), GAIA_PASSPHRASE: passphrase },
        stdio: ['ignore', log, log],
      });
      this.child = child;
      if (child.pid) this.guard = startGuard(child.pid, this.dir);
      this.exited = new Promise((resolve) => {
        const end = (err?: NodeJS.ErrnoException) => {
          this.failure = err;
          this.ended = true;
          resolve();
        };
        child.once('error', end);
        child.once('exit', () => end());
      });
      // A forgotten stop must not keep the test run from ending.
      child.unref();
    } finally {
      fs.closeSync(log);
    }

    const deadline = Date.now() + startTimeout;
    for (;;) {
      // Asked before the log is read, so that the last words are in it.
      const ended = this.ended;
      const out = fs.readFileSync(logFile, 'utf8');
      if (this.failure) throw startError(bin, this.failure);
      if (ended) throw new Error(`gaiatest: the daemon ended while starting: ${out}`);
      if (out.includes(readyLine)) return;
      if (Date.now() > deadline) {
        throw new Error(`gaiatest: the daemon was not ready in time: ${out}`);
      }
      await new Promise((resolve) => setTimeout(resolve, 50));
    }
  }

  async stop(): Promise<void> {
    if (this.child && !this.ended) {
      this.child.kill('SIGTERM');
      const kill = setTimeout(() => this.child?.kill('SIGKILL'), stopTimeout);
      await this.exited;
      clearTimeout(kill);
    }
    this.guard?.kill('SIGKILL');
    fs.rmSync(this.dir, { recursive: true, force: true, maxRetries: 3 });
  }
}

/**
 * Starts a process that ends the daemon and removes its files when this process
 * ends without calling stop, however that happens: its standard input closes
 * then. An exit handler does not run inside Jest, nor when a test run is killed.
 */
function startGuard(daemonPid: number, dir: string): ChildProcess {
  const script = `
    const [pid, dir] = process.argv.slice(1);
    process.stdin.resume().once('close', () => {
      try { process.kill(Number(pid), 'SIGKILL'); } catch {}
      require('fs').rmSync(dir, { recursive: true, force: true, maxRetries: 10, retryDelay: 100 });
    });`;
  const guard = spawn(process.execPath, ['-e', script, String(daemonPid), dir], {
    // Ctrl+C in the terminal must not end it before it has done its work.
    detached: true,
    env: cleanEnv(),
    stdio: ['pipe', 'ignore', 'ignore'],
  });
  guard.once('error', () => undefined);
  guard.unref();
  (guard.stdin as net.Socket).unref();
  return guard;
}

function startError(bin: string, err: NodeJS.ErrnoException): Error {
  return err.code === 'ENOENT'
    ? new Error('gaiatest: cannot find the Gaia binary: put it in PATH or set GAIA_BIN to its path')
    : new Error(`gaiatest: start ${bin}: ${err.message}`);
}

/** The secrets as `gaia secrets import` reads them: client, namespace, name, value. */
function byClient(secrets: SecretsMap): Record<string, SecretsMap> {
  const result: Record<string, SecretsMap> = {};
  for (const [namespace, values] of Object.entries(secrets)) {
    const owner = namespace === commonName ? commonName : clientName;
    result[owner] = { ...result[owner], [namespace]: values };
  }
  return result;
}

async function runGaia(bin: string, args: string[]): Promise<void> {
  try {
    await promisify(execFile)(bin, args, { env: cleanEnv(), timeout: startTimeout });
  } catch (err) {
    const { message, stdout = '' } = err as Error & { stdout?: string };
    // The message has the command and its stderr.
    const detail = `${message}\n${stdout}`;
    throw new Error(`gaiatest: a command of Gaia failed: ${detail}`);
  }
}

/** The environment without Gaia's variables, which would point the test daemon at the files of another one. */
function cleanEnv(): NodeJS.ProcessEnv {
  return Object.fromEntries(Object.entries(process.env).filter(([name]) => !name.startsWith('GAIA_')));
}

function writePrivate(file: string, text: string): void {
  fs.writeFileSync(file, text, { mode: 0o600 });
}

function freeAddr(): Promise<string> {
  return new Promise((resolve, reject) => {
    const server = net.createServer();
    server.once('error', reject);
    server.listen(0, '127.0.0.1', () => {
      const { port } = server.address() as net.AddressInfo;
      server.close(() => resolve(`127.0.0.1:${port}`));
    });
  });
}
