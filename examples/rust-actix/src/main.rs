//! Reference Actix service. Signatures only so far.

mod startup;

use actix_web::web;
use startup::{fetch_secret, load_secret, Secret};

#[actix_web::main]
async fn main() {
    let limit = std::time::Duration::from_secs(10);
    if let Err(err) = load_secret(|name| std::env::var(name).ok(), fetch_secret, limit).await {
        eprintln!("rust-actix: {err}");
        std::process::exit(1);
    }
}

fn loaded_line(_secret: &Secret) -> String {
    String::new()
}

fn routes(_config: &mut web::ServiceConfig) {}

#[cfg(test)]
mod tests {
    use super::*;
    use actix_web::{test, App};

    const MARKER: &str = "s3cr3t-marker-value-6f1d";

    #[actix_web::test]
    async fn the_routes_answer_with_the_length_and_never_the_value() {
        let secret = web::Data::new(Secret(MARKER.to_string()));
        let app = test::init_service(App::new().app_data(secret.clone()).configure(routes)).await;

        for (path, status, body) in [
            ("/health", 200, "ok\n".to_string()),
            ("/", 200, format!("secret loaded ({} characters)\n", MARKER.len())),
            ("/database_url", 404, String::new()),
        ] {
            let request = test::TestRequest::get().uri(path).to_request();
            let response = test::call_service(&app, request).await;
            assert_eq!(response.status().as_u16(), status, "GET {path}");
            let answer = test::read_body(response).await;
            assert_eq!(answer, body.as_bytes(), "GET {path}");
        }

        assert_eq!(
            loaded_line(&secret),
            format!(
                "rust-actix: read production/database_url over mTLS ({} characters)",
                MARKER.len()
            )
        );
    }
}
