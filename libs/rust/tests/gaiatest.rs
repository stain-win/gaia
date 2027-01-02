//! Starts real daemons: GAIA_BIN must name the gaia binary.

use gaia_client::gaiatest::{GaiaTestServer, GaiaTestServerOptions};
use gaia_client::GaiaClient;
use std::collections::BTreeMap;

/// Tells whether there is a binary to test with. In CI a missing one is an
/// error: a skipped test would hide that nothing was tested.
fn has_binary() -> bool {
    let found = std::env::var_os("GAIA_BIN").is_some();
    assert!(
        found || std::env::var_os("CI").is_none(),
        "GAIA_BIN is not set in CI"
    );
    if !found {
        eprintln!("GAIA_BIN not set; skipping integration test");
    }
    found
}

async fn read_all(server: &GaiaTestServer) -> BTreeMap<String, String> {
    let mut client = GaiaClient::connect(server.client_config()).await.unwrap();
    let namespaces = client.list_secrets(None).await.unwrap();
    namespaces
        .into_iter()
        .flat_map(|n| {
            let name = n.name;
            n.secrets
                .into_iter()
                .map(move |s| (format!("{name}/{}", s.id), s.value))
        })
        .collect()
}

#[tokio::test]
async fn serves_the_secrets() {
    if !has_binary() {
        return;
    }
    let value = "a\nb\tc \"ü😀\" ";
    let server = GaiaTestServer::start(
        GaiaTestServerOptions::default()
            .with_secret("app", "db-password", value)
            .with_secret("common", "shared", "for all"),
    )
    .await
    .unwrap();

    let want = BTreeMap::from([
        ("app/db-password".to_string(), value.to_string()),
        ("common/shared".to_string(), "for all".to_string()),
    ]);
    assert_eq!(read_all(&server).await, want);

    let mut client = GaiaClient::connect(server.client_config()).await.unwrap();
    let secret = client.get_secret("app", "db-password").await.unwrap();
    assert_eq!(secret.value, value);
    assert!(client.get_secret("app", "missing").await.is_err());
    server.stop().await;
}

// The directory holds a client's files only: no CA key and no admin certificate.
#[tokio::test]
async fn is_empty_and_hands_out_only_the_client_bundle() {
    if !has_binary() {
        return;
    }
    let server = GaiaTestServer::start(Default::default()).await.unwrap();
    assert!(read_all(&server).await.is_empty());

    let mut names: Vec<_> = std::fs::read_dir(&server.cert_dir)
        .unwrap()
        .map(|e| e.unwrap().file_name().into_string().unwrap())
        .collect();
    names.sort();
    assert_eq!(names, ["ca.crt", "gaia_client.crt", "gaia_client.key"]);
}

#[tokio::test]
async fn stop_and_drop_leave_nothing_behind() {
    if !has_binary() {
        return;
    }
    let (stopped, dropped) = tokio::join!(
        GaiaTestServer::start(Default::default()),
        GaiaTestServer::start(Default::default())
    );
    let (stopped, dropped) = (stopped.unwrap(), dropped.unwrap());
    let left = [
        (stopped.addr.clone(), stopped.cert_dir.clone()),
        (dropped.addr.clone(), dropped.cert_dir.clone()),
    ];
    stopped.stop().await;
    drop(dropped);
    for (addr, cert_dir) in left {
        assert!(!cert_dir.exists(), "{cert_dir:?} is still there");
        assert!(
            std::net::TcpStream::connect(&addr).is_err(),
            "the daemon still listens on {addr}"
        );
    }
}

#[tokio::test]
async fn reports_a_missing_binary() {
    let options = GaiaTestServerOptions {
        bin: Some("/nonexistent/gaia".to_string()),
        ..Default::default()
    };
    let err = GaiaTestServer::start(options).await.err().unwrap();
    assert!(err.to_string().contains("GAIA_BIN"), "{err}");
}

#[cfg(unix)]
#[tokio::test]
async fn reports_what_the_binary_said() {
    use std::os::unix::fs::PermissionsExt;
    let dir = tempfile::tempdir().unwrap();
    let bin = dir.path().join("gaia");
    std::fs::write(&bin, "#!/bin/sh\necho 'no such luck' >&2\nexit 3\n").unwrap();
    std::fs::set_permissions(&bin, std::fs::Permissions::from_mode(0o700)).unwrap();
    let options = GaiaTestServerOptions {
        bin: Some(bin.to_str().unwrap().to_string()),
        ..Default::default()
    };
    let err = GaiaTestServer::start(options).await.err().unwrap();
    assert!(err.to_string().contains("no such luck"), "{err}");
}

// A test process that exits or is killed drops nothing.
#[cfg(unix)]
#[tokio::test]
async fn ends_with_the_test_process() {
    if !has_binary() {
        return;
    }
    if let Some(out) = std::env::var_os("GAIATEST_EXIT") {
        let server = GaiaTestServer::start(Default::default()).await.unwrap();
        let text = format!("{}\n{}", server.addr, server.cert_dir.display());
        std::fs::write(out, text).unwrap();
        std::process::exit(1);
    }
    let dir = tempfile::tempdir().unwrap();
    let out = dir.path().join("server");
    std::process::Command::new(std::env::current_exe().unwrap())
        .args(["--exact", "ends_with_the_test_process"])
        .env("GAIATEST_EXIT", &out)
        .output()
        .unwrap();
    let text = std::fs::read_to_string(out).unwrap();
    let (addr, cert_dir) = text.split_once('\n').unwrap();
    for _ in 0..200 {
        if std::net::TcpStream::connect(addr).is_err() && !std::path::Path::new(cert_dir).exists() {
            return;
        }
        std::thread::sleep(std::time::Duration::from_millis(50));
    }
    panic!("the daemon on {addr} or its files in {cert_dir} are still there");
}
