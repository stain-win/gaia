//! Reference Actix service: reads one secret from Gaia over mTLS before it
//! listens, keeps it in memory and serves HTTP. Nothing it prints or answers
//! holds anything derived from the value except its length.

mod startup;

use std::fmt::Display;
use std::time::Duration;

use actix_web::{get, web, App, HttpServer};
use gaia_client::{GaiaClient, GaiaClientConfig, GaiaError};
use startup::{load_secret, Bundle, Secret, NAMESPACE, SECRET_ID};

/// One limit over connecting and reading the secret.
const STARTUP_LIMIT: Duration = Duration::from_secs(10);
const LISTEN: (&str, u16) = ("0.0.0.0", 8080);

#[actix_web::main]
async fn main() {
    let getenv = |name: &str| std::env::var(name).ok();
    let secret = match load_secret(getenv, fetch_secret, STARTUP_LIMIT).await {
        Ok(secret) => secret,
        // There is no retry loop: restarting is left to whatever runs the service.
        Err(err) => fail(err),
    };
    println!("{}", loaded_line(&secret));
    if let Err(err) = serve(secret).await {
        fail(err);
    }
}

/// Connects over mTLS and reads the secret.
pub async fn fetch_secret(bundle: Bundle) -> Result<String, GaiaError> {
    let config = GaiaClientConfig::new(
        bundle.address,
        bundle.ca_cert,
        bundle.client_cert,
        bundle.client_key,
    );
    let mut client = GaiaClient::connect(config).await?;
    Ok(client.get_secret(NAMESPACE, SECRET_ID).await?.value)
}

/// Prints one line and exits.
fn fail(err: impl Display) -> ! {
    eprintln!("rust-actix: {err}");
    std::process::exit(1)
}

/// The one line printed once the secret is in memory.
fn loaded_line(secret: &Secret) -> String {
    format!(
        "rust-actix: read {NAMESPACE}/{SECRET_ID} over mTLS ({} characters)",
        secret.length()
    )
}

#[get("/health")]
async fn health() -> &'static str {
    "ok\n"
}

/// A route gets the secret as `web::Data<Secret>`. Use it to open your database
/// or call your upstream; never write it to a response or a log.
#[get("/")]
async fn index(secret: web::Data<Secret>) -> String {
    format!("secret loaded ({} characters)\n", secret.length())
}

fn routes(config: &mut web::ServiceConfig) {
    config.service(health).service(index);
}

/// Listens until SIGINT or SIGTERM, then lets running requests finish.
async fn serve(secret: Secret) -> std::io::Result<()> {
    let secret = web::Data::new(secret);
    HttpServer::new(move || App::new().app_data(secret.clone()).configure(routes))
        .shutdown_timeout(5)
        .bind(LISTEN)?
        .run()
        .await
}

#[cfg(test)]
mod tests {
    use super::*;
    use actix_web::test;

    const MARKER: &str = "s3cr3t-marker-value-6f1d";

    #[actix_web::test]
    async fn the_routes_answer_with_the_length_and_never_the_value() {
        let secret = web::Data::new(Secret(MARKER.to_string()));
        let app = test::init_service(App::new().app_data(secret.clone()).configure(routes)).await;

        for (path, status, body) in [
            ("/health", 200, "ok\n".to_string()),
            (
                "/",
                200,
                format!("secret loaded ({} characters)\n", MARKER.len()),
            ),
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
