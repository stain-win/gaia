//! Starts a real, temporary Gaia daemon for integration tests.
//!
//! Enable the `gaiatest` feature in the development dependencies. The `gaia`
//! binary must be in `PATH` or named by the `GAIA_BIN` environment variable.
//! The daemon runs in unsafe mode: never give it a real secret.
//!
//! ```rust,no_run
//! use gaia_client::gaiatest::{GaiaTestServer, GaiaTestServerOptions};
//! use gaia_client::GaiaClient;
//!
//! # async fn example() {
//! let server = GaiaTestServer::start(
//!     GaiaTestServerOptions::default().with_secret("app", "db-password", "test"),
//! )
//! .await
//! .unwrap();
//!
//! let mut client = GaiaClient::connect(server.client_config()).await.unwrap();
//! let secret = client.get_secret("app", "db-password").await.unwrap();
//! assert_eq!(secret.value, "test");
//!
//! server.stop().await;
//! # }
//! ```

use crate::GaiaClientConfig;
use std::collections::HashMap;
use std::ffi::OsStr;
use std::fmt;
use std::fs::{self, OpenOptions};
use std::io;
use std::net::TcpListener;
use std::path::{Path, PathBuf};
use std::process::{Child, Command, Stdio};
use std::thread::sleep;
use std::time::{Duration, Instant};

/// The registered client whose certificate tests connect with. The daemon
/// reserves `gaia_client`, the name of the certificate files.
const CLIENT_NAME: &str = "gaiatest";
/// Both the client and the namespace of the shared secrets.
const COMMON_NAME: &str = "common";
/// The last line that `gaia dev` prints when it is unlocked.
const READY_LINE: &str = "Press Ctrl+C to stop.";
const START_TIMEOUT: Duration = Duration::from_secs(30);

/// Options for configuring the test server.
#[derive(Debug, Default, Clone)]
pub struct GaiaTestServerOptions {
    /// Path to the gaia binary. Defaults to `GAIA_BIN` env var or PATH lookup.
    pub bin: Option<String>,
    /// Master passphrase for the temporary daemon. Defaults to `"gaiatest-dev"`.
    pub passphrase: Option<String>,
    /// Secrets to store before `start` returns, as namespace, name and value.
    /// The namespace `common` holds the secrets shared by all clients.
    pub secrets: HashMap<String, HashMap<String, String>>,
}

impl GaiaTestServerOptions {
    /// Adds one secret to store before `start` returns.
    pub fn with_secret(
        mut self,
        namespace: impl Into<String>,
        id: impl Into<String>,
        value: impl Into<String>,
    ) -> Self {
        self.secrets
            .entry(namespace.into())
            .or_default()
            .insert(id.into(), value.into());
        self
    }
}

/// Why the test server did not start, with the output of the daemon.
pub struct GaiaTestServerError(String);

impl fmt::Display for GaiaTestServerError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.0)
    }
}

// `unwrap` prints this: show the daemon's lines as lines.
impl fmt::Debug for GaiaTestServerError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        fmt::Display::fmt(self, f)
    }
}

impl std::error::Error for GaiaTestServerError {}

fn failed(what: impl fmt::Display) -> impl FnOnce(io::Error) -> GaiaTestServerError {
    move |err| GaiaTestServerError(format!("gaiatest: {what}: {err}"))
}

/// A temporary Gaia daemon process for use in tests.
///
/// The daemon is stopped and its files are removed by [`stop`](Self::stop), or
/// when the value is dropped, also by a failing test.
pub struct GaiaTestServer {
    /// gRPC address of the running daemon, e.g. `"127.0.0.1:50123"`.
    pub addr: String,
    /// Directory containing `ca.crt`, `gaia_client.crt`, `gaia_client.key`.
    /// They belong to a registered client, not to an administrator.
    pub cert_dir: PathBuf,
    // Dropped in this order: the process ends before its files go.
    _daemon: Daemon,
    _dir: tempfile::TempDir,
}

/// Ends the daemon process when dropped.
struct Daemon {
    process: Child,
    guard: Option<Child>,
}

impl Drop for Daemon {
    fn drop(&mut self) {
        if let Some(guard) = &mut self.guard {
            let _ = guard.kill();
            let _ = guard.wait();
        }
        let _ = self.process.kill();
        let _ = self.process.wait();
    }
}

/// Starts a process that ends the daemon and removes its files when this process
/// ends without dropping the server, for example because it is killed. Its
/// standard input closes then. There is none where there is no `sh`, as on Windows.
fn start_guard(daemon: &Child, dir: &Path) -> Option<Child> {
    // Ctrl+C in the terminal must not end it before it has done its work.
    const SCRIPT: &str =
        r#"trap '' INT HUP TERM; read -r _; kill -9 "$1"; rm -rf "$2"; sleep 1; rm -rf "$2""#;
    Command::new("sh")
        .args(["-c", SCRIPT, "gaiatest-guard", &daemon.id().to_string()])
        .arg(dir)
        // Nothing is written to the pipe. It lives as long as this process.
        .stdin(Stdio::piped())
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .spawn()
        .ok()
}

impl GaiaTestServer {
    /// Starts a temporary Gaia daemon. It is unlocked and holds the secrets of
    /// the options when this returns.
    ///
    /// # Errors
    /// Returns the output of the daemon if it does not start, or if a secret
    /// cannot be stored.
    pub async fn start(opts: GaiaTestServerOptions) -> Result<Self, GaiaTestServerError> {
        tokio::task::spawn_blocking(move || start(opts))
            .await
            .map_err(|err| GaiaTestServerError(format!("gaiatest: {err}")))?
    }

    /// Returns what [`GaiaClient::connect`](crate::GaiaClient::connect) needs
    /// to connect to the daemon.
    pub fn client_config(&self) -> GaiaClientConfig {
        GaiaClientConfig::new(
            self.addr.clone(),
            self.cert_dir.join("ca.crt"),
            self.cert_dir.join("gaia_client.crt"),
            self.cert_dir.join("gaia_client.key"),
        )
    }

    /// Stops the daemon and removes its files, private keys included.
    pub async fn stop(self) {
        let _ = tokio::task::spawn_blocking(move || drop(self)).await;
    }
}

fn start(opts: GaiaTestServerOptions) -> Result<GaiaTestServer, GaiaTestServerError> {
    let bin = opts
        .bin
        .or_else(|| std::env::var("GAIA_BIN").ok().filter(|b| !b.is_empty()))
        .unwrap_or_else(|| "gaia".to_string());
    // Only the owner can open this directory.
    let dir = tempfile::Builder::new()
        .prefix("gaiatest-")
        .tempdir()
        .map_err(failed("create a temporary directory"))?;
    let addr = TcpListener::bind("127.0.0.1:0")
        .and_then(|l| l.local_addr())
        .map_err(failed("find a free port"))?
        .to_string();

    let config = dir.path().join("config.yaml");
    write_private(&config, &format!("daemon:\n  listen_addr: \"{addr}\"\n"))?;
    let log = dir.path().join("daemon.log");
    write_private(&log, "")?;
    let open_log = || {
        OpenOptions::new()
            .append(true)
            .open(&log)
            .map_err(failed("open the daemon's log"))
    };
    let daemon_dir = dir.path().join("daemon");
    let child = gaia(&bin, &config)
        .arg("dev")
        .arg("--dir")
        .arg(&daemon_dir)
        .env(
            "GAIA_PASSPHRASE",
            opts.passphrase.as_deref().unwrap_or("gaiatest-dev"),
        )
        .stdin(Stdio::null())
        .stdout(open_log()?)
        .stderr(open_log()?)
        .spawn()
        .map_err(|err| match err.kind() {
            io::ErrorKind::NotFound => GaiaTestServerError(
                "gaiatest: cannot find the Gaia binary: put it in PATH or set GAIA_BIN to its path"
                    .to_string(),
            ),
            _ => failed(format!("start {bin}"))(err),
        })?;
    let mut server = GaiaTestServer {
        addr,
        cert_dir: dir.path().join("client"),
        _daemon: Daemon {
            guard: start_guard(&child, dir.path()),
            process: child,
        },
        _dir: dir,
    };
    wait_ready(&mut server._daemon.process, &log)?;

    let config = daemon_dir.join("gaia-config.yaml");
    run(gaia(&bin, &config)
        .args(["clients", "register", CLIENT_NAME, "--output-dir"])
        .arg(&server.cert_dir))?;
    for ext in ["crt", "key"] {
        fs::rename(
            server.cert_dir.join(format!("{CLIENT_NAME}.{ext}")),
            server.cert_dir.join(format!("gaia_client.{ext}")),
        )
        .map_err(failed("name the client's files"))?;
    }
    if !opts.secrets.is_empty() {
        let file = server._dir.path().join("secrets.json");
        write_private(&file, &import_json(&opts.secrets))?;
        let imported = run(gaia(&bin, &config).args(["secrets", "import"]).arg(&file));
        let _ = fs::remove_file(&file);
        imported?;
    }
    Ok(server)
}

/// The secrets as `gaia secrets import` reads them: client, namespace, name, value.
fn import_json(secrets: &HashMap<String, HashMap<String, String>>) -> String {
    let mut by_client: HashMap<&str, HashMap<&str, &HashMap<String, String>>> = HashMap::new();
    for (namespace, values) in secrets {
        let owner = if namespace == COMMON_NAME {
            COMMON_NAME
        } else {
            CLIENT_NAME
        };
        by_client
            .entry(owner)
            .or_default()
            .insert(namespace, values);
    }
    serde_json::json!(by_client).to_string()
}

/// A gaia command without Gaia's own variables, which would point the test
/// daemon at the files of another one.
fn gaia(bin: &str, config: &Path) -> Command {
    let mut cmd = Command::new(bin);
    for (name, _) in std::env::vars_os() {
        if name.to_string_lossy().starts_with("GAIA_") {
            cmd.env_remove(name);
        }
    }
    cmd.arg(OsStr::new("--config")).arg(config);
    cmd
}

fn run(cmd: &mut Command) -> Result<(), GaiaTestServerError> {
    let out = cmd
        .stdin(Stdio::null())
        .output()
        .map_err(failed("run gaia"))?;
    if out.status.success() {
        return Ok(());
    }
    Err(GaiaTestServerError(format!(
        "gaiatest: a command of Gaia failed: {cmd:?}: {}\n{}{}",
        out.status,
        String::from_utf8_lossy(&out.stdout),
        String::from_utf8_lossy(&out.stderr)
    )))
}

/// Returns when the daemon has written that it is unlocked.
fn wait_ready(daemon: &mut Child, log: &Path) -> Result<(), GaiaTestServerError> {
    let started = Instant::now();
    loop {
        // Asked before the log is read, so that the last words are in it.
        let ended = daemon
            .try_wait()
            .map_err(failed("watch the daemon"))?
            .is_some();
        let bytes = fs::read(log).map_err(failed("read the daemon's log"))?;
        let out = String::from_utf8_lossy(&bytes);
        if ended {
            return Err(GaiaTestServerError(format!(
                "gaiatest: the daemon ended while starting: {out}"
            )));
        }
        if out.contains(READY_LINE) {
            return Ok(());
        }
        if started.elapsed() > START_TIMEOUT {
            return Err(GaiaTestServerError(format!(
                "gaiatest: the daemon was not ready in time: {out}"
            )));
        }
        sleep(Duration::from_millis(50));
    }
}

fn write_private(path: &Path, text: &str) -> Result<(), GaiaTestServerError> {
    fs::write(path, text).map_err(failed(format!("write {}", path.display())))
}
