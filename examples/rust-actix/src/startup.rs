//! What happens before the service listens: read the four variables, check that
//! each bundle file can be read and looks like what it should be, then connect
//! and fetch the secret within one time limit. Every failure is one line with its
//! cause, fix and docs page, and none holds anything taken from the secret or
//! from the content of a bundle file.

use std::error::Error;
use std::fmt;
use std::future::Future;
use std::io;
use std::time::Duration;

use actix_web::rt::time::timeout;
use gaia_client::GaiaError;

pub const NAMESPACE: &str = "production";
pub const SECRET_ID: &str = "database_url";

const URL_GUIDE: &str = "https://stain-win.github.io/integrations/rust-actix";
const URL_CERT_VALID: &str = "https://stain-win.github.io/troubleshooting/cert.valid";
const URL_PERMISSIONS: &str = "https://stain-win.github.io/troubleshooting/cert.permissions";
const URL_LOCKED: &str = "https://stain-win.github.io/troubleshooting/database.unlocked";
const URL_POLICY: &str = "https://stain-win.github.io/troubleshooting/policy.access";
const URL_REACHABLE: &str = "https://stain-win.github.io/troubleshooting/daemon.reachable";

/// The secret, held in memory. It has no `Debug` or `Display`, so it cannot end
/// up in a log line by accident.
pub struct Secret(pub String);

impl Secret {
    /// The only thing about the value that this service ever shows.
    pub fn length(&self) -> usize {
        self.0.chars().count()
    }
}

/// Why the service cannot start, what to do and where to read more.
pub struct StartupError {
    cause: String,
    fix: &'static str,
    url: &'static str,
}

impl fmt::Display for StartupError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        // A wrapped error can span lines; the report is always one line.
        let cause = self.cause.split_whitespace().collect::<Vec<_>>().join(" ");
        write!(
            f,
            "cannot read {NAMESPACE}/{SECRET_ID}: {cause}. Fix: {}. See {}",
            self.fix, self.url
        )
    }
}

/// The four values the client is configured with.
pub struct Bundle {
    pub address: String,
    pub ca_cert: String,
    pub client_cert: String,
    pub client_key: String,
}

/// Returns the configuration once all four variables are set and each bundle
/// file can be read and holds the PEM block its variable says. The client's own
/// file errors carry no path, and it dials with a file that is no certificate, so
/// the files are read here first.
fn check_bundle(getenv: impl Fn(&str) -> Option<String>) -> Result<Bundle, StartupError> {
    let required = |name: &str| {
        getenv(name)
            .filter(|value| !value.is_empty())
            .ok_or_else(|| StartupError {
                cause: format!("{name} is not set"),
                fix: "set the four GAIA_* variables, as compose.gaia.yaml does",
                url: URL_GUIDE,
            })
    };
    let bundle = Bundle {
        address: required("GAIA_ADDRESS")?,
        ca_cert: required("GAIA_CA_CERT")?,
        client_cert: required("GAIA_CLIENT_CERT")?,
        client_key: required("GAIA_CLIENT_KEY")?,
    };
    for (name, path) in [
        ("GAIA_CA_CERT", &bundle.ca_cert),
        ("GAIA_CLIENT_CERT", &bundle.client_cert),
        ("GAIA_CLIENT_KEY", &bundle.client_key),
    ] {
        // A directory opens and only then fails, so the file is read, not opened.
        let content = std::fs::read(path).map_err(|err| bundle_error(name, path, &err))?;
        check_pem(name, path, &content)?;
    }
    Ok(bundle)
}

/// Refuses a file without the PEM block that the variable `name` asks for. Only
/// the marker lines are looked at, and nothing of the file is reported.
fn check_pem(name: &str, path: &str, content: &[u8]) -> Result<(), StartupError> {
    let (kind, begin, end) = if name == "GAIA_CLIENT_KEY" {
        ("private key", "-----BEGIN ", "PRIVATE KEY-----")
    } else {
        (
            "certificate",
            "-----BEGIN CERTIFICATE-----",
            "-----END CERTIFICATE-----",
        )
    };
    let text = String::from_utf8_lossy(content);
    if text.contains(begin) && text.contains(end) {
        return Ok(());
    }
    Err(StartupError {
        cause: format!("{name} names {path}, and that file is not a PEM {kind}"),
        fix: "use the three files that `gaia clients register rust-actix` wrote, all from the same registration",
        url: URL_CERT_VALID,
    })
}

/// Reports the bundle file that the variable `name` cannot read.
fn bundle_error(name: &str, path: &str, err: &io::Error) -> StartupError {
    match err.kind() {
        io::ErrorKind::NotFound => StartupError {
            cause: format!("{name} names {path}, and that file does not exist"),
            fix: "mount the bundle that `gaia clients register rust-actix` wrote and point the variable at it",
            url: URL_CERT_VALID,
        },
        io::ErrorKind::PermissionDenied => StartupError {
            cause: format!("{name} names {path}, and this process cannot open it (permission denied)"),
            fix: "run the service as the user that registered the client; the key stays mode 0600, readable by that user only",
            url: URL_PERMISSIONS,
        },
        _ => StartupError {
            cause: format!("{name} cannot be opened: {path}: {err}"),
            fix: "point the variable at a file of the bundle that `gaia clients register rust-actix` wrote",
            url: URL_CERT_VALID,
        },
    }
}

/// Maps the gRPC status code of the daemon's answer to its cause and fix.
pub fn status_failure(code: i32, detail: &str) -> StartupError {
    match code {
        // FailedPrecondition
        9 => StartupError {
            cause: "the Gaia daemon is locked".to_string(),
            fix: "unlock it (in the Docker Compose stack: docker compose restart daemon)",
            url: URL_LOCKED,
        },
        // PermissionDenied, which the daemon also uses for a revoked or
        // unregistered client. A policy changes neither.
        7 if detail.contains("client has been revoked") => StartupError {
            cause: "client has been revoked".to_string(),
            fix: "ask the operator, who may have revoked it on purpose; only with their agreement register a new client name, import the secret under it and mount its bundle",
            url: URL_CERT_VALID,
        },
        7 if detail.contains("client is not registered") => StartupError {
            cause: "client is not registered".to_string(),
            fix: "register it with `gaia clients register rust-actix`, import the secret and mount the bundle it wrote",
            url: URL_CERT_VALID,
        },
        7 => StartupError {
            cause: "the policy of this client does not allow it".to_string(),
            fix: "give rust-actix read and list on rust-actix/production/*",
            url: URL_POLICY,
        },
        // NotFound
        5 => StartupError {
            cause: "the daemon has no such secret for this client".to_string(),
            fix: "import production/database_url for the client rust-actix",
            url: URL_GUIDE,
        },
        _ => unreachable_daemon(detail),
    }
}

/// A transport or TLS failure, no answer in time and anything else met on the way.
fn unreachable_daemon(detail: &str) -> StartupError {
    // The alert of a daemon that could not verify the client's signature: the key
    // is not the key of the certificate. The client dials with such a pair.
    if detail.contains("received fatal alert: DecryptError") {
        return StartupError {
            cause: format!("the daemon rejected the client certificate and key: {detail}"),
            fix: "use the three files that `gaia clients register rust-actix` wrote, all from the same registration",
            url: URL_CERT_VALID,
        };
    }
    // The same refusal when the closed connection is seen before the alert. The
    // daemon was reached, but it can also have stopped just then.
    if detail.contains("closed because of a broken pipe") {
        return StartupError {
            cause: format!("the daemon closed the connection before it answered: {detail}"),
            fix: "use the three files that `gaia clients register rust-actix` wrote, all from the same registration; if they are, check that the daemon still runs",
            url: URL_CERT_VALID,
        };
    }
    StartupError {
        cause: format!("cannot reach the Gaia daemon: {detail}"),
        fix: "check that the daemon runs and that GAIA_ADDRESS is a name its server certificate carries",
        url: URL_REACHABLE,
    }
}

/// `text` followed by the innermost cause behind `err`, when there is one. A
/// transport error says only "transport error"; the reason is further down.
pub fn described(text: &str, err: &(dyn Error + 'static)) -> String {
    let mut cause = err.source();
    while let Some(deeper) = cause.and_then(Error::source) {
        cause = Some(deeper);
    }
    match cause {
        Some(cause) => format!("{text}: {cause}"),
        None => text.to_string(),
    }
}

/// Maps an error of the client to its cause and fix. The library also declares
/// `DaemonLocked` and `DaemonOffline`, but never returns them.
pub fn explain(err: &GaiaError) -> StartupError {
    match err {
        GaiaError::StatusError(status) => {
            status_failure(status.code() as i32, &described(status.message(), &**status))
        }
        // A file that could be read a moment ago: the client gives no path.
        GaiaError::IoError(io) => StartupError {
            cause: format!("the client cannot read a file of the certificate bundle: {io}"),
            fix: "check that the three files of the bundle exist and that the service's user can read them",
            url: if io.kind() == io::ErrorKind::PermissionDenied {
                URL_PERMISSIONS
            } else {
                URL_CERT_VALID
            },
        },
        // Raised before anything is dialled: a PEM block that does not load, or a
        // host name in GAIA_ADDRESS that is not a valid one. The client keeps only
        // the text of the cause.
        GaiaError::TlsError(text) => StartupError {
            cause: format!("the client cannot set up TLS from the certificate bundle and GAIA_ADDRESS: {text}"),
            fix: "use the three files that `gaia clients register rust-actix` wrote and a GAIA_ADDRESS of the form host:port",
            url: URL_CERT_VALID,
        },
        other => unreachable_daemon(&described(&other.to_string(), other)),
    }
}

/// Reads the secret once, with the client bundle that `getenv` names. `limit`
/// covers connecting and reading together, because the client sets no connect
/// time limit of its own. An empty value is a failure.
pub async fn load_secret<F, Fut>(
    getenv: impl Fn(&str) -> Option<String>,
    fetch: F,
    limit: Duration,
) -> Result<Secret, StartupError>
where
    F: FnOnce(Bundle) -> Fut,
    Fut: Future<Output = Result<String, GaiaError>>,
{
    let bundle = check_bundle(getenv)?;
    let value = match timeout(limit, fetch(bundle)).await {
        Ok(Ok(value)) => value,
        Ok(Err(err)) => return Err(explain(&err)),
        Err(_) => return Err(unreachable_daemon(&format!("no answer within {limit:?}"))),
    };
    if value.is_empty() {
        return Err(StartupError {
            cause: format!("{NAMESPACE}/{SECRET_ID} is empty"),
            fix: "import a value for the client rust-actix that is not empty",
            url: URL_GUIDE,
        });
    }
    Ok(Secret(value))
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::collections::HashMap;
    use std::os::unix::fs::PermissionsExt;
    use std::path::PathBuf;
    use std::sync::atomic::{AtomicUsize, Ordering};

    // The URLs are written out here, not taken from the code above, so a wrong
    // one there fails.
    const GUIDE: &str = "https://stain-win.github.io/integrations/rust-actix";
    const CERT_VALID: &str = "https://stain-win.github.io/troubleshooting/cert.valid";
    const PERMISSIONS: &str = "https://stain-win.github.io/troubleshooting/cert.permissions";
    const LOCKED: &str = "https://stain-win.github.io/troubleshooting/database.unlocked";
    const POLICY: &str = "https://stain-win.github.io/troubleshooting/policy.access";
    const REACHABLE: &str = "https://stain-win.github.io/troubleshooting/daemon.reachable";

    const FILES: [&str; 3] = ["GAIA_CA_CERT", "GAIA_CLIENT_CERT", "GAIA_CLIENT_KEY"];

    /// Three throwaway bundle files and the four variables that name them.
    /// Nothing listens on the address.
    struct Fixture {
        dir: PathBuf,
        env: HashMap<&'static str, String>,
    }

    impl Fixture {
        fn new() -> Self {
            static NEXT: AtomicUsize = AtomicUsize::new(0);
            let dir = std::env::temp_dir().join(format!(
                "gaia-rust-actix-{}-{}",
                std::process::id(),
                NEXT.fetch_add(1, Ordering::Relaxed)
            ));
            std::fs::create_dir_all(&dir).unwrap();
            let mut env = HashMap::from([("GAIA_ADDRESS", "127.0.0.1:1".to_string())]);
            for (name, file) in FILES
                .iter()
                .zip(["ca.crt", "rust-actix.crt", "rust-actix.key"])
            {
                let path = dir.join(file);
                // The marker lines of a PEM block around a body that is none:
                // enough for the checks here, and no certificate or key.
                let kind = if file.ends_with(".key") {
                    "PRIVATE KEY"
                } else {
                    "CERTIFICATE"
                };
                let pem = format!("-----BEGIN {kind}-----\nTUFSS0VS\n-----END {kind}-----\n");
                std::fs::write(&path, pem).unwrap();
                env.insert(name, path.display().to_string());
            }
            Fixture { dir, env }
        }

        fn getenv(&self) -> impl Fn(&str) -> Option<String> + '_ {
            |name| self.env.get(name).cloned()
        }

        fn remove(&self, name: &str) {
            std::fs::remove_file(&self.env[name]).unwrap();
        }
    }

    impl Drop for Fixture {
        fn drop(&mut self) {
            let _ = std::fs::remove_dir_all(&self.dir);
        }
    }

    /// The shape every startup message has: one line with a cause, a fix and a URL.
    fn check(message: &str, url: &str, wanted: &[&str]) {
        assert!(
            message.starts_with("cannot read production/database_url: "),
            "does not say what could not be read: {message:?}"
        );
        assert!(message.contains(". Fix: "), "no fix: {message:?}");
        assert!(
            message.ends_with(&format!(". See {url}")),
            "does not end with {url}: {message:?}"
        );
        assert!(
            !message.contains(['\r', '\n']),
            "more than one line: {message:?}"
        );
        for want in wanted {
            assert!(message.contains(want), "lacks {want:?}: {message:?}");
        }
    }

    /// Runs the loader with a daemon that must not be contacted.
    async fn refused_before_connecting(fixture: &Fixture) -> String {
        let outcome = load_secret(
            fixture.getenv(),
            |_| async { panic!("the daemon was contacted") },
            Duration::from_secs(5),
        )
        .await;
        outcome.err().expect("the loader succeeded").to_string()
    }

    /// Runs the loader with a daemon that answers `answer`.
    async fn answered(answer: Result<String, GaiaError>) -> Result<Secret, String> {
        let fixture = Fixture::new();
        load_secret(
            fixture.getenv(),
            |_| async move { answer },
            Duration::from_secs(5),
        )
        .await
        .map_err(|err| err.to_string())
    }

    #[actix_web::test]
    async fn an_unset_variable_is_named_before_any_file() {
        for name in [
            "GAIA_ADDRESS",
            "GAIA_CA_CERT",
            "GAIA_CLIENT_CERT",
            "GAIA_CLIENT_KEY",
        ] {
            let mut fixture = Fixture::new();
            // No bundle file exists, so opening one first would report a file.
            for file in FILES {
                fixture.remove(file);
            }
            fixture.env.remove(name);
            let message = refused_before_connecting(&fixture).await;
            check(&message, GUIDE, &[&format!("{name} is not set")]);

            fixture.env.insert(name, String::new());
            let message = refused_before_connecting(&fixture).await;
            check(&message, GUIDE, &[&format!("{name} is not set")]);
        }
    }

    #[actix_web::test]
    async fn a_missing_bundle_file_is_named_with_its_path() {
        for name in FILES {
            let fixture = Fixture::new();
            fixture.remove(name);
            let message = refused_before_connecting(&fixture).await;
            check(
                &message,
                CERT_VALID,
                &[name, &fixture.env[name], "does not exist"],
            );
        }
    }

    #[actix_web::test]
    async fn the_files_are_checked_in_the_order_ca_certificate_key() {
        let fixture = Fixture::new();
        fixture.remove("GAIA_CLIENT_CERT");
        fixture.remove("GAIA_CLIENT_KEY");
        let message = refused_before_connecting(&fixture).await;
        check(&message, CERT_VALID, &["GAIA_CLIENT_CERT"]);

        fixture.remove("GAIA_CA_CERT");
        let message = refused_before_connecting(&fixture).await;
        check(&message, CERT_VALID, &["GAIA_CA_CERT"]);
    }

    #[actix_web::test]
    async fn an_unreadable_bundle_file_is_named_with_its_path() {
        for name in FILES {
            let fixture = Fixture::new();
            let path = &fixture.env[name];
            std::fs::set_permissions(path, std::fs::Permissions::from_mode(0o000)).unwrap();
            if std::fs::File::open(path).is_ok() {
                return; // root opens a file of any mode
            }
            let message = refused_before_connecting(&fixture).await;
            check(
                &message,
                PERMISSIONS,
                &[
                    name,
                    path,
                    "permission denied",
                    "the user that registered the client",
                    "mode 0600",
                ],
            );
            for forbidden in ["0644", "0666", "0777", "sudo", "root", "--unsafe"] {
                assert!(
                    !message.contains(forbidden),
                    "suggests {forbidden}: {message:?}"
                );
            }
        }
    }

    // A directory opens like a file and fails only when read; the client's own
    // error would not say which variable names it.
    #[actix_web::test]
    async fn a_bundle_path_that_is_not_a_file_is_named_too() {
        let mut fixture = Fixture::new();
        fixture
            .env
            .insert("GAIA_CLIENT_CERT", fixture.dir.display().to_string());
        let message = refused_before_connecting(&fixture).await;
        check(
            &message,
            CERT_VALID,
            &[
                "GAIA_CLIENT_CERT cannot be opened",
                &fixture.env["GAIA_CLIENT_CERT"],
            ],
        );
    }

    #[test]
    fn daemon_status_codes_map_to_their_pages() {
        for (code, url, want) in [
            (9, LOCKED, "the Gaia daemon is locked"),
            (7, POLICY, "policy"),
            (5, GUIDE, "no such secret"),
            (14, REACHABLE, "cannot reach the Gaia daemon: detail"),
            (2, REACHABLE, "cannot reach the Gaia daemon: detail"),
        ] {
            check(&status_failure(code, "detail").to_string(), url, &[want]);
        }
    }

    // The daemon's own words for them (apps/gaia/daemon/revocation.go).
    #[actix_web::test]
    async fn a_revoked_or_unregistered_client_is_not_told_to_change_its_policy() {
        for (said, fix) in [
            (
                "client has been revoked",
                "ask the operator, who may have revoked it on purpose",
            ),
            (
                "client is not registered",
                "gaia clients register rust-actix",
            ),
        ] {
            // As the library hands it on: a boxed status with the code 7.
            for message in [
                status_failure(7, said).to_string(),
                status_failure(7, &format!("{said}: and a cause")).to_string(),
            ] {
                check(&message, CERT_VALID, &[said, fix]);
                assert!(!message.contains("policy"), "{message:?}");
            }
        }
    }

    #[derive(Debug)]
    struct Chain(&'static str, Option<Box<Chain>>);

    impl fmt::Display for Chain {
        fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
            f.write_str(self.0)
        }
    }

    impl Error for Chain {
        fn source(&self) -> Option<&(dyn Error + 'static)> {
            self.1
                .as_deref()
                .map(|cause| cause as &(dyn Error + 'static))
        }
    }

    #[test]
    fn the_last_cause_is_added_to_the_text() {
        let link = |text, cause: Option<Chain>| Chain(text, cause.map(Box::new));
        let deep = link("outer", Some(link("middle", Some(link("refused", None)))));
        assert_eq!(
            described("transport error", &deep),
            "transport error: refused"
        );
        let alone = link("outer", None);
        assert_eq!(described("transport error", &alone), "transport error");
    }

    #[actix_web::test]
    async fn an_error_without_a_status_means_the_daemon_is_unreachable() {
        let message = answered(Err(GaiaError::ConnectionError("refused\nby peer".into())))
            .await
            .err()
            .expect("the loader succeeded");
        check(
            &message,
            REACHABLE,
            &["cannot reach the Gaia daemon", "refused by peer"],
        );
    }

    // The client dials with these and then reports a daemon that cannot be
    // reached, so they are refused here.
    #[actix_web::test]
    async fn a_file_that_is_not_what_its_variable_says_is_named() {
        let certificate = "-----BEGIN CERTIFICATE-----\nTUFSS0VS\n-----END CERTIFICATE-----\n";
        for (name, kind, content) in [
            ("GAIA_CA_CERT", "certificate", "MARKER not a certificate\n"),
            ("GAIA_CA_CERT", "certificate", ""),
            (
                "GAIA_CA_CERT",
                "certificate",
                "-----BEGIN CERTIFICATE-----\nMARKER cut off\n",
            ),
            (
                "GAIA_CLIENT_CERT",
                "certificate",
                "MARKER not a certificate\n",
            ),
            ("GAIA_CLIENT_KEY", "private key", "MARKER not a key\n"),
            ("GAIA_CLIENT_KEY", "private key", certificate),
        ] {
            let fixture = Fixture::new();
            std::fs::write(&fixture.env[name], content).unwrap();
            let message = refused_before_connecting(&fixture).await;
            let want = format!(
                "{name} names {}, and that file is not a PEM {kind}",
                fixture.env[name]
            );
            check(&message, CERT_VALID, &[&want]);
            assert!(!message.contains("MARKER"), "shows the file: {message:?}");
        }
    }

    // A key of another certificate loads, and only the daemon can tell: this is
    // the text the client has for its alert.
    #[actix_web::test]
    async fn a_key_the_daemon_rejects_is_not_called_unreachable() {
        let alert = "transport error: received fatal alert: DecryptError";
        let message = answered(Err(GaiaError::ConnectionError(alert.into())))
            .await
            .err()
            .expect("the loader succeeded");
        check(
            &message,
            CERT_VALID,
            &["the daemon rejected the client certificate and key"],
        );
        assert!(!message.contains("cannot reach"), "{message:?}");
    }

    // The other text the client has for that refusal, seen in some runs against a
    // live daemon.
    #[actix_web::test]
    async fn a_connection_the_daemon_closes_is_not_called_unreachable() {
        let closed = "transport error: stream closed because of a broken pipe";
        let message = answered(Err(GaiaError::ConnectionError(closed.into())))
            .await
            .err()
            .expect("the loader succeeded");
        check(
            &message,
            CERT_VALID,
            &["the daemon closed the connection before it answered"],
        );
        assert!(!message.contains("cannot reach"), "{message:?}");
    }

    // The published client's own error, not a stand-in: the files have the marker
    // lines of a certificate and a key, and nothing inside them loads.
    #[actix_web::test]
    async fn a_bundle_the_client_cannot_load_is_not_called_unreachable() {
        let fixture = Fixture::new();
        let message = load_secret(
            fixture.getenv(),
            crate::fetch_secret,
            Duration::from_secs(5),
        )
        .await
        .err()
        .expect("the loader succeeded")
        .to_string();
        check(&message, CERT_VALID, &["cannot set up TLS"]);
    }

    #[actix_web::test]
    async fn a_file_error_from_the_client_is_not_called_unreachable() {
        for (kind, url) in [
            (std::io::ErrorKind::NotFound, CERT_VALID),
            (std::io::ErrorKind::PermissionDenied, PERMISSIONS),
        ] {
            let message = answered(Err(GaiaError::IoError(kind.into())))
                .await
                .err()
                .expect("the loader succeeded");
            check(&message, url, &["certificate bundle"]);
        }
    }

    #[actix_web::test]
    async fn a_daemon_that_never_answers_ends_at_the_time_limit() {
        let fixture = Fixture::new();
        let started = std::time::Instant::now();
        let outcome = load_secret(
            fixture.getenv(),
            |_| std::future::pending(),
            Duration::from_millis(50),
        )
        .await;
        let message = outcome.err().expect("the loader succeeded").to_string();
        check(&message, REACHABLE, &["no answer within 50ms"]);
        assert!(started.elapsed() < Duration::from_secs(5));
    }

    #[actix_web::test]
    async fn an_empty_value_is_refused() {
        let message = answered(Ok(String::new()))
            .await
            .err()
            .expect("the loader succeeded");
        check(&message, GUIDE, &["production/database_url is empty"]);
    }

    #[actix_web::test]
    async fn a_value_is_kept_in_memory() {
        let secret = answered(Ok("s3cr3t".to_string())).await.expect("refused");
        assert_eq!(secret.0, "s3cr3t");
        assert_eq!(secret.length(), 6);
    }
}
