//! What happens before the service listens. Signatures only so far.

use std::error::Error;
use std::fmt;
use std::future::Future;
use std::time::Duration;

use gaia_client::GaiaError;

pub const NAMESPACE: &str = "production";
pub const SECRET_ID: &str = "database_url";

/// The secret, held in memory. It has no `Debug` or `Display`.
pub struct Secret(pub String);

impl Secret {
    pub fn length(&self) -> usize {
        0
    }
}

pub struct StartupError {
    cause: String,
}

impl fmt::Display for StartupError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(&self.cause)
    }
}

fn not_written() -> StartupError {
    StartupError {
        cause: "not written".to_string(),
    }
}

pub struct Bundle {
    pub address: String,
    pub ca_cert: String,
    pub client_cert: String,
    pub client_key: String,
}

pub fn status_failure(_code: i32, _detail: &str) -> StartupError {
    not_written()
}

pub fn explain(_err: &GaiaError) -> StartupError {
    not_written()
}

pub fn described(text: &str, _err: &(dyn Error + 'static)) -> String {
    text.to_string()
}

pub async fn load_secret<F, Fut>(
    _getenv: impl Fn(&str) -> Option<String>,
    _fetch: F,
    _limit: Duration,
) -> Result<Secret, StartupError>
where
    F: FnOnce(Bundle) -> Fut,
    Fut: Future<Output = Result<String, GaiaError>>,
{
    Err(not_written())
}

pub async fn fetch_secret(_bundle: Bundle) -> Result<String, GaiaError> {
    Ok(String::new())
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
    const GUIDE: &str = "https://docs.gaia.dev/integrations/rust-actix";
    const CERT_VALID: &str = "https://docs.gaia.dev/troubleshooting/cert.valid";
    const PERMISSIONS: &str = "https://docs.gaia.dev/troubleshooting/cert.permissions";
    const LOCKED: &str = "https://docs.gaia.dev/troubleshooting/database.unlocked";
    const POLICY: &str = "https://docs.gaia.dev/troubleshooting/policy.access";
    const REACHABLE: &str = "https://docs.gaia.dev/troubleshooting/daemon.reachable";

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
            for (name, file) in FILES.iter().zip(["ca.crt", "rust-actix.crt", "rust-actix.key"]) {
                let path = dir.join(file);
                std::fs::write(&path, "not a certificate\n").unwrap();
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
        assert!(!message.contains(['\r', '\n']), "more than one line: {message:?}");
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
        for name in ["GAIA_ADDRESS", "GAIA_CA_CERT", "GAIA_CLIENT_CERT", "GAIA_CLIENT_KEY"] {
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
            check(&message, CERT_VALID, &[name, &fixture.env[name], "does not exist"]);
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
            std::fs::set_permissions(path, std::fs::Permissions::from_mode(0)).unwrap();
            if std::fs::File::open(path).is_ok() {
                return; // root opens a file of any mode
            }
            let message = refused_before_connecting(&fixture).await;
            check(
                &message,
                PERMISSIONS,
                &[name, path, "permission denied", "the user that registered the client", "mode 0600"],
            );
            for forbidden in ["0644", "0666", "0777", "sudo", "root", "--unsafe"] {
                assert!(!message.contains(forbidden), "suggests {forbidden}: {message:?}");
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
            &["GAIA_CLIENT_CERT cannot be opened", &fixture.env["GAIA_CLIENT_CERT"]],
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

    #[derive(Debug)]
    struct Chain(&'static str, Option<Box<Chain>>);

    impl fmt::Display for Chain {
        fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
            f.write_str(self.0)
        }
    }

    impl Error for Chain {
        fn source(&self) -> Option<&(dyn Error + 'static)> {
            self.1.as_deref().map(|cause| cause as &(dyn Error + 'static))
        }
    }

    #[test]
    fn the_last_cause_is_added_to_the_text() {
        let link = |text, cause: Option<Chain>| Chain(text, cause.map(Box::new));
        let deep = link("outer", Some(link("middle", Some(link("refused", None)))));
        assert_eq!(described("transport error", &deep), "transport error: refused");
        let alone = link("outer", None);
        assert_eq!(described("transport error", &alone), "transport error");
    }

    #[actix_web::test]
    async fn an_error_without_a_status_means_the_daemon_is_unreachable() {
        let message = answered(Err(GaiaError::ConnectionError("refused\nby peer".into())))
            .await
            .err()
            .expect("the loader succeeded");
        check(&message, REACHABLE, &["cannot reach the Gaia daemon", "refused by peer"]);
    }

    // The published client's own error, not a stand-in: its transport errors keep
    // the cause out of their text.
    #[actix_web::test]
    async fn a_transport_error_of_the_client_carries_its_cause() {
        let fixture = Fixture::new();
        let message = load_secret(fixture.getenv(), fetch_secret, Duration::from_secs(5))
            .await
            .err()
            .expect("the loader succeeded")
            .to_string();
        check(&message, REACHABLE, &["transport error: "]);
        assert!(
            !message.contains("transport error: transport error. Fix"),
            "no cause: {message:?}"
        );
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
        let secret = answered(Ok("s3cr3t".to_string())).await.ok().expect("refused");
        assert_eq!(secret.0, "s3cr3t");
        assert_eq!(secret.length(), 6);
    }
}
