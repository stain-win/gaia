use gaia_client::{GaiaClient, GaiaClientConfig};

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    // The daemon's address and the three files of a registered client
    let config = GaiaClientConfig::new(
        std::env::var("GAIA_ADDRESS")?,
        std::env::var("GAIA_CA_CERT")?,
        std::env::var("GAIA_CLIENT_CERT")?,
        std::env::var("GAIA_CLIENT_KEY")?,
    );

    // Connect to the Gaia daemon
    let mut client = GaiaClient::connect(config).await?;

    // Get a specific secret
    println!("Fetching secret from production namespace...");
    match client.get_secret("production", "database_url").await {
        Ok(secret) => {
            println!("Secret ID: {}", secret.id);
            // Never print or log the value itself.
            println!("The value has {} characters", secret.value.chars().count());
        }
        Err(e) => {
            eprintln!("Failed to fetch secret: {}", e);
        }
    }

    Ok(())
}
