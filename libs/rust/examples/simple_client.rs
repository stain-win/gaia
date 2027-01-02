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

    // List available namespaces
    let namespaces = client.list_secrets(None).await?;
    println!("\nAvailable namespaces:");
    for ns in namespaces {
        println!("  - {}", ns.name);
    }

    Ok(())
}
