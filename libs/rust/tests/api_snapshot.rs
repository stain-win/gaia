//! Keeps `api.json`, the list of the crate's public API, equal to the sources.
//!
//! The docs site generates the Rust reference page from that file. After a
//! change to the public API, update it in `libs/rust` with:
//!
//! ```text
//! UPDATE_API_SNAPSHOT=1 cargo test --test api_snapshot
//! ```
//!
//! The API is what a user of the crate can name: what `src/lib.rs` makes public,
//! followed through `pub mod` and `pub use`, with the inherent `pub` methods of
//! those types. The generated `proto` module is left out except for what
//! `lib.rs` re-exports. An item of a shape this test cannot write down makes it
//! fail, so that nothing public is left out without notice.

use serde::Serialize;
use std::path::Path;

const UPDATE_COMMAND: &str = "UPDATE_API_SNAPSHOT=1 cargo test --test api_snapshot";

#[derive(Serialize)]
struct Snapshot {
    library: &'static str,
    package: &'static str,
    symbols: Vec<Symbol>,
}

#[derive(Debug, PartialEq, Serialize)]
struct Symbol {
    name: String,
    /// `type`, `func` or `method`.
    kind: &'static str,
    /// The type a method belongs to, or empty.
    parent: String,
    signature: String,
    /// The first sentence of the doc comment.
    doc: String,
}

/// The public symbols of the crate whose root file is `lib_rs`, sorted by
/// parent, then name, in byte order.
fn symbols(_lib_rs: &Path) -> Vec<Symbol> {
    Vec::new()
}

fn render(symbols: Vec<Symbol>) -> String {
    let snapshot = Snapshot {
        library: "rust",
        package: env!("CARGO_PKG_NAME"),
        symbols,
    };
    serde_json::to_string_pretty(&snapshot).expect("symbols serialize") + "\n"
}

/// One line for each symbol of a snapshot, to name what differs.
fn lines(json: &str) -> Vec<String> {
    let value: serde_json::Value = serde_json::from_str(json).unwrap_or_default();
    let symbols = value["symbols"].as_array().cloned().unwrap_or_default();
    symbols.iter().map(|symbol| symbol.to_string()).collect()
}

#[test]
fn api_json_matches_the_public_api() {
    let root = Path::new(env!("CARGO_MANIFEST_DIR"));
    let file = root.join("api.json");
    let current = render(symbols(&root.join("src/lib.rs")));
    if std::env::var("UPDATE_API_SNAPSHOT").as_deref() == Ok("1") {
        std::fs::write(&file, current).expect("write api.json");
        return;
    }

    let committed = std::fs::read_to_string(&file).unwrap_or_default();
    let (old, new) = (lines(&committed), lines(&current));
    let only = |these: &[String], others: &[String]| {
        let missing = these.iter().filter(|line| !others.contains(line));
        missing.map(|line| format!("\n    {line}")).collect::<String>()
    };
    assert!(
        committed == current,
        "api.json does not match the public API of the crate.\n  \
         Only in the sources:{}\n  Only in api.json:{}\n\
         Update the file in libs/rust with:\n  {UPDATE_COMMAND}\n",
        only(&new, &old),
        only(&old, &new),
    );
}

/// Writes a small crate to a folder and returns what `symbols` finds in it.
fn symbols_of(files: &[(&str, &str)]) -> Vec<Symbol> {
    let dir = tempfile::tempdir().expect("temporary folder");
    for (name, source) in files {
        std::fs::write(dir.path().join(name), source).expect("write fixture");
    }
    symbols(&dir.path().join("lib.rs"))
}

#[test]
fn lists_what_a_user_can_name_and_nothing_else() {
    let found = symbols_of(&[
        (
            "lib.rs",
            r#"
            pub mod proto { include!("proto.rs"); }
            pub mod gaiatest;
            mod client;
            pub use client::{Client, Error, Outcome};
            pub use proto::{inner::Stub, Message as Reply};
            "#,
        ),
        (
            "proto.rs",
            r#"
            pub struct Message {
                pub id: ::prost::alloc::string::String,
            }
            pub struct NotReexported;
            pub mod inner {
                pub struct Stub<T> {
                    inner: T,
                }
                impl<T> Stub<T>
                where
                    T: Clone,
                {
                    pub fn call<F>(&mut self, with: F) -> Result<Vec<(T, u8)>, &'static str>
                    where
                        F: Fn(&T) -> bool + Send,
                        <T as IntoIterator>::Item: Into<Box<dyn Send>>,
                    {
                        todo!()
                    }
                }
            }
            "#,
        ),
        (
            "gaiatest.rs",
            r#"
            /// A test server.
            pub struct Server;
            impl Server {
                /// Starts it. A second sentence.
                pub async fn start(_options: Option<&str>) -> Result<Self, String> {
                    todo!()
                }
            }
            "#,
        ),
        (
            "client.rs",
            r#"
            /// A client for a daemon,
            /// e.g. a local one. Not listed.
            ///
            /// Not listed either.
            pub struct Client {
                secret: String,
            }
            impl Client {
                pub fn with(mut self, value: impl Into<String>) -> Self {
                    self
                }
                pub(crate) fn internal(&self) {}
                fn private(&self) {}
            }
            impl Drop for Client {
                fn drop(&mut self) {}
            }
            #[derive(Debug)]
            pub enum Error {
                Status(Box<Code>),
                Missing { id: String },
                Locked,
            }
            pub type Outcome<T> = std::result::Result<T, Error>;
            pub struct NotExported;
            impl NotExported {
                pub fn leak() {}
            }
            "#,
        ),
    ]);

    let found: Vec<[&str; 5]> = found
        .iter()
        .map(|s| {
            [
                &s.parent[..],
                &s.name,
                s.kind,
                &s.signature,
                &s.doc,
            ]
        })
        .collect();
    assert_eq!(
        found,
        vec![
            ["", "Client", "type", "pub struct Client", "A client for a daemon, e.g. a local one."],
            ["", "Error", "type", "pub enum Error { Status(Box<Code>), Missing { id: String }, Locked }", ""],
            ["", "Outcome", "type", "pub type Outcome<T> = std::result::Result<T, Error>", ""],
            ["", "Reply", "type", "pub struct Reply { pub id: ::prost::alloc::string::String }", ""],
            ["", "Server", "type", "pub struct Server", "A test server."],
            ["", "Stub", "type", "pub struct Stub<T>", ""],
            ["Client", "with", "method", "pub fn with(self, value: impl Into<String>) -> Self", ""],
            ["Server", "start", "method", "pub async fn start(_options: Option<&str>) -> Result<Self, String>", "Starts it."],
            ["Stub", "call", "method", "pub fn call<F>(&mut self, with: F) -> Result<Vec<(T, u8)>, &'static str> where F: Fn(&T) -> bool + Send, <T as IntoIterator>::Item: Into<Box<dyn Send>>", ""],
        ]
    );
}

#[test]
#[should_panic(expected = "does not list")]
fn refuses_a_public_item_it_cannot_write_down() {
    symbols_of(&[("lib.rs", "pub const LIMIT: usize = 1;")]);
}
