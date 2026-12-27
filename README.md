<h1>
    <img src="gaia_logo_transparent.png" align="left" height="50px" alt="Gaia Logo" />
    <span>Gaia: Self-Hosted Secrets Management</span>
</h1>

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go)](https://go.dev)
[![Node Version](https://img.shields.io/badge/Node-14+-339933?logo=node.js)](https://nodejs.org)

Gaia is a **lightweight, secure, and self-hosted secrets management daemon** designed for developers and small teams. Think of it as a "toy version of HashiCorp Vault" with a carefully cherry-picked feature set that makes it easy and fun to use.

**Perfect for small web projects where Docker secrets are too simple and Vault is overkill.**

<p align="center">
  <img src="./demo/gaia-demo.gif" alt="Gaia demo — CLI quickstart and TUI" width="800"/>
</p>

<p align="center">
  <em>One command to spin up a local dev daemon, plus a beautiful interactive TUI.</em>
</p>

---

## Table of Contents

- [Why Gaia?](#why-gaia)
- [Key Features](#key-features)
- [Core Concepts](#core-concepts)
- [Quick Start](#quick-start)
- [Installation](#installation)
- [Using the TUI (Terminal UI)](#using-the-tui-terminal-ui)
- [Client Libraries](#client-libraries)
  - [Go Client](#go-client)
  - [JavaScript/TypeScript Client](#javascripttypescript-client)
  - [Rust Client](#rust-client)
- [CLI Reference](#cli-reference)
  - [Daemon Management](#daemon-management)
  - [Initialization](#initialization)
  - [Certificate Management](#certificate-management)
  - [Client Management](#client-management)
  - [Policy Management](#policy-management)
  - [Secret Management](#secret-management)
  - [Bulk Import/Export](#bulk-importexport)
- [Configuration](#configuration)
- [Audit Logging](#audit-logging)
- [Production Deployment](#production-deployment)
- [Architecture & Security](#architecture--security)
- [Building from Source](#building-from-source)
- [Contributing](#contributing)
- [License](#license)

---

## Why Gaia?

**The Problem:** You're building a small web application and need to manage secrets (API keys, database passwords, certificates). What do you use?

- **Environment variables?** Not secure, hard to rotate, scattered across servers
- **`.env` files?** Even worse - often committed to git by accident
- **HashiCorp Vault?** Overkill for a small team, complex setup, high resource usage
- **Docker secrets?** Limited functionality, tight Docker coupling

**The Solution:** Gaia provides a secure, self-hosted middle ground:

✅ **Simple to set up** - Single binary, one command to start  
✅ **Secure by default** - AES-256-GCM encryption, mTLS authentication  
✅ **Easy to use** - Beautiful TUI, simple CLI, clean API  
✅ **Developer-friendly** - Client libraries for Go, Node.js, and Rust  
✅ **Self-hosted** - Your secrets stay on your infrastructure  
✅ **Lightweight** - Minimal resource usage, perfect for small VPS  
✅ **Backup & Migration** - Built-in import/export for easy backups and migrations  

---

## Key Features

### 🔒 Security First

- **AES-256-GCM Encryption** - All secrets encrypted at rest
- **Master Passphrase** - Single passphrase protects entire database
- **mTLS Authentication** - Only trusted clients can connect
- **Locked/Unlocked State** - Daemon starts locked, must be unlocked to serve secrets
- **Scrypt Key Derivation** - Industry-standard password hashing

### 🎨 Beautiful Interface

- **Interactive TUI** - Manage secrets, clients, and certificates visually
- **Real-time Status** - See daemon status (locked/unlocked/offline) at a glance
- **Easy Navigation** - Intuitive keyboard shortcuts
- **State-Aware Menus** - Options adapt based on daemon state

### 🚀 Developer Experience

- **Go Client Library** - First-class Go support
- **JavaScript/TypeScript Client** - Full-featured npm package
- **Rust Client Library** - High-performance async Rust support
- **Environment Injection** - Replace `.env` files seamlessly
- **Simple gRPC API** - Clean, strongly-typed interface
- **Multiple Namespaces** - Organize secrets logically

### 🛠️ Operations

- **Systemd Support** - Run as a system service
- **Audit Logging** - Track all secret access
- **Cross-Platform** - Linux, macOS, Windows support
- **Bulk Import/Export** - Backup, migrate, and clone environments
- **Easy Backup** - Single encrypted database file
- **Certificate Management** - Built-in mTLS cert generation
- **Easy Backup** - Single encrypted database file
- **Certificate Management** - Built-in mTLS cert generation

---

## Core Concepts

### Architecture

Gaia uses a **client-server architecture**:

```
┌─────────────┐         mTLS/gRPC          ┌──────────────┐
│             │  ───────────────────────>  │              │
│  Your App   │                            │ Gaia Daemon  │
│  (Client)   │  <───────────────────────  │   (Server)   │
│             │      Encrypted Secrets     │              │
└─────────────┘                            └──────────────┘
                                                   │
                                                   │
                                            ┌──────▼──────┐
                                            │   BoltDB    │
                                            │  (AES-GCM)  │
                                            └─────────────┘
```

### Data Organization

Secrets are organized in a **three-level hierarchy**:

```
Client
  └─ Namespace
      └─ Secret (key-value pair)
```

**Example:**
```
web-app-production
  ├─ database
  │   ├─ url: postgres://...
  │   └─ password: ******
  └─ api-keys
      ├─ stripe: sk_live_...
      └─ sendgrid: SG.***
```

### Special "Common" Namespace

The **common** namespace is accessible by all clients:

```
common (reserved)
  ├─ production
  │   ├─ database_url: postgres://...
  │   └─ api_key: ******
  └─ staging
      └─ api_key: ******
```

This is perfect for shared configuration that all applications need.

### Lock/Unlock State

The daemon operates in two states:

- **🔒 Locked** - Database encrypted, secrets inaccessible, master key not in memory
- **🔓 Unlocked** - Secrets can be read/written, master key in memory

This design minimizes the window for memory-scraping attacks.

---

## Quick Start

### 1. Install Gaia

```bash
# Download the latest release (Linux amd64)
TAG=$(curl -s "https://api.github.com/repos/stain-win/gaia/releases?per_page=1" | grep '"tag_name":' | cut -d '"' -f 4)
VERSION=${TAG#v}
wget https://github.com/stain-win/gaia/releases/download/${TAG}/gaia_${VERSION}_Linux_x86_64.tar.gz

# Extract and install
tar -xzf gaia_${VERSION}_Linux_x86_64.tar.gz
chmod +x gaia
sudo mv gaia /usr/local/bin/

# Verify installation
gaia version
```

For other platforms, see the [Installation](#installation) section.

### 2. Try It Instantly (Local Dev Mode)

Want to kick the tyres without generating production certificates or a strong
passphrase? Use **unsafe local dev mode** — it auto-initialises, auto-unlocks,
and (optionally) seeds secrets into a throwaway `./gaia-dev` directory:

```bash
cat > seed.yaml <<'EOF'
secrets:
  - namespace: production
    key: api_key
    value: dev-key-123
EOF

# One command: init + unlock + seed, all in ./gaia-dev
GAIA_PASSPHRASE=devpass gaia dev --seed seed.yaml
```

> ⚠️ **Dev mode is not for production.** Passphrase strength is not enforced and
> the database is permanently flagged unsafe — it can never be promoted to a
> production database. Use it for local development, demos, and CI only.

### 3. Run the Setup Wizard (Recommended for real use)

The easiest way to get started is with the interactive setup wizard:

```bash
gaia setup
```

This wizard will:
- ✓ Create all necessary directories
- ✓ Generate mTLS certificates  
- ✓ Initialize the encrypted database
- ✓ Guide you through setting a master passphrase
- ✓ Optionally start the daemon

**That's it!** You're ready to use Gaia.

<details>
<summary>Alternative: Manual Setup</summary>

If you prefer to set up manually:

```bash
# Generate certificates (stored in OS-specific config directory)
gaia certs generate

# Initialize the encrypted database
gaia init
# Enter your master passphrase when prompted

# Start the daemon
gaia start
```

</details>

### 4. Use the TUI

```bash
# Launch the interactive interface
gaia
```

### 5. Unlock and Add Secrets

In the TUI:
1. Select **"Unlock Gaia"** and enter your passphrase
2. Go to **"Manage Data"** → **"Add New Record"**
3. Add your first secret!

---

## Installation

### Pre-built Binaries

Download from the [releases page](https://github.com/stain-win/gaia/releases).

The commands below pick the newest release, release candidates included. The tag
starts with `v` (`v1.2.3`) and the file names leave it out
(`gaia_1.2.3_Linux_x86_64.tar.gz`), so they use `TAG` for one and `VERSION` for
the other.

#### Linux (amd64)

```bash
# Download the latest version
TAG=$(curl -s "https://api.github.com/repos/stain-win/gaia/releases?per_page=1" | grep '"tag_name":' | cut -d '"' -f 4)
VERSION=${TAG#v}
wget https://github.com/stain-win/gaia/releases/download/${TAG}/gaia_${VERSION}_Linux_x86_64.tar.gz

# Extract
tar -xzf gaia_${VERSION}_Linux_x86_64.tar.gz

# Install
chmod +x gaia
sudo mv gaia /usr/local/bin/

# Verify
gaia version
```

#### Linux (arm64)

```bash
# Download the latest version
TAG=$(curl -s "https://api.github.com/repos/stain-win/gaia/releases?per_page=1" | grep '"tag_name":' | cut -d '"' -f 4)
VERSION=${TAG#v}
wget https://github.com/stain-win/gaia/releases/download/${TAG}/gaia_${VERSION}_Linux_arm64.tar.gz

# Extract and install
tar -xzf gaia_${VERSION}_Linux_arm64.tar.gz
chmod +x gaia
sudo mv gaia /usr/local/bin/
```

#### macOS (Apple Silicon - M1/M2/M3)

```bash
# Download the latest version
TAG=$(curl -s "https://api.github.com/repos/stain-win/gaia/releases?per_page=1" | grep '"tag_name":' | cut -d '"' -f 4)
VERSION=${TAG#v}
curl -LO https://github.com/stain-win/gaia/releases/download/${TAG}/gaia_${VERSION}_Darwin_arm64.tar.gz

# Extract and install
tar -xzf gaia_${VERSION}_Darwin_arm64.tar.gz
chmod +x gaia
sudo mv gaia /usr/local/bin/
```

#### macOS (Intel)

```bash
# Download the latest version
TAG=$(curl -s "https://api.github.com/repos/stain-win/gaia/releases?per_page=1" | grep '"tag_name":' | cut -d '"' -f 4)
VERSION=${TAG#v}
curl -LO https://github.com/stain-win/gaia/releases/download/${TAG}/gaia_${VERSION}_Darwin_x86_64.tar.gz

# Extract and install
tar -xzf gaia_${VERSION}_Darwin_x86_64.tar.gz
chmod +x gaia
sudo mv gaia /usr/local/bin/
```

#### Windows (amd64)

Download the `.zip` file from the [releases page](https://github.com/stain-win/gaia/releases/latest) and extract it to a directory in your PATH.

Or using PowerShell:

```powershell
# Get latest version
$TAG = @(Invoke-RestMethod -Uri "https://api.github.com/repos/stain-win/gaia/releases?per_page=1")[0].tag_name
$VERSION = $TAG -replace '^v', ''

# Download
Invoke-WebRequest -Uri "https://github.com/stain-win/gaia/releases/download/$TAG/gaia_${VERSION}_Windows_x86_64.zip" -OutFile "gaia.zip"

# Extract
Expand-Archive -Path gaia.zip -DestinationPath .

# Move to a directory in your PATH
Move-Item gaia.exe C:\Windows\System32\
```

#### Verifying Downloads

All releases include checksums, and `checksums.txt` itself is signed with
[cosign](https://github.com/sigstore/cosign) (keyless, via the repository's
GitHub Actions identity). `gaia update --install` performs both verifications
automatically; to verify a manual download, with `TAG` still set from the commands above:

```bash
# Download checksums and their signature bundle
wget https://github.com/stain-win/gaia/releases/download/${TAG}/checksums.txt
wget https://github.com/stain-win/gaia/releases/download/${TAG}/checksums.txt.sigstore.json

# 1. Authenticate the checksums file (proves it came from this repo's release workflow)
cosign verify-blob \
  --bundle checksums.txt.sigstore.json \
  --certificate-identity "https://github.com/stain-win/gaia/.github/workflows/release.yml@refs/tags/${TAG}" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt

# 2. Verify the archive against the authenticated checksums (Linux/macOS)
sha256sum -c --ignore-missing checksums.txt
```

> Releases published before signing was introduced only have checksums. `gaia update --install`
> refuses a release without a signature unless you pass `--skip-signature`.

### From Source

```bash
# Prerequisites: Go 1.26+, protoc
git clone https://github.com/stain-win/gaia.git
cd gaia

# Build
make build

# Binary will be in ./bin/gaia
sudo cp bin/gaia /usr/local/bin/
```

### Verify Installation

```bash
gaia version
```

---

## Using the TUI (Terminal UI)

The **Terminal User Interface (TUI)** is the easiest way to manage Gaia.

### Launching

```bash
# Just run gaia (default command is TUI)
gaia
```

The TUI opens with a short splash and uses a few small animations (a turning
globe while it waits for the daemon, a status pill that turns when Gaia
unlocks, a selection bar that glides between menu entries); set `NO_MOTION=1`
(or `REDUCE_MOTION=1`) in the environment to skip the splash and draw every
screen still.

### Features

#### Main Menu

- **Unlock Gaia** - Unlock the daemon with your passphrase (when locked)
- **Manage Data** - Add, view, and manage secrets
- **Manage Certificates** - Create and register client certificates
- **Settings** - See how Gaia is configured and change what is safe to change
- **Quit** - Exit the TUI

#### Status Bar

- **Daemon Status** - A pill at the right of the header: `● UNLOCKED`, `◐ LOCKED`, or `○ OFFLINE`
- **Status Messages** - Operation results and notifications, in a coloured bar above the key help at the bottom

#### Data Management

- **Add New Record** - Create a new secret
  - Select client and namespace
  - Enter key and value
  - Secrets are encrypted immediately
  
- **List All Records** - Browse all secrets
  - Navigate by client and namespace
  - View secret values (masked by default)
  - Organized table view

#### Certificate Management

- **Register Client** - Create a new client with certificates
  - Generates mTLS certificate pair
  - Registers client in database
  - Certificates saved to disk

#### Settings

Shows each setting with its value and where the value comes from: `default`,
`file` (your `gaia-config.yaml`) or `env` (a `GAIA_*` variable). It works while
the daemon is locked or stopped, because it reads the configuration of the
terminal you run it in; a daemon started with other flags or variables can
differ.

- **Editable** (marked `›`): refresh interval, request timeout, log level,
  certificate validity and CA validity. `Enter` opens the editor, which changes
  that one line of the config file and keeps your comments.
- **Read-only**: listen address, file locations, extra admin names and
  everything about auditing. `Enter` says why. Change these in the config file.
- Secrets are never shown: the audit hashing key reads `set` or `not set`, and a
  webhook is listed without its address.

The refresh interval and the request timeout take effect at once. The log level,
and the validity of certificates the daemon issues, need a daemon restart, after
which Gaia is locked again unless it starts with a passphrase file.

#### Keyboard Shortcuts

- **↑/↓** - Navigate menu items
- **Enter** - Select option
- **b** - Go back (most screens)
- **Esc** - Cancel/go back (forms)
- **q** - Quit application
- **Ctrl+C** - Force quit

#### State-Aware Behavior

The TUI adapts to daemon state:

**When Locked:**
- "Unlock Gaia" option appears first
- "Manage Data" disabled with warning
- Attempting data access shows: "Cannot access data - Gaia is locked. Please unlock first."

**When Unlocked:**
- "Unlock Gaia" option hidden
- All data operations available
- Full functionality

**When Offline:**
- Shows "(Offline)" indicators
- Data operations blocked
- Clear message to start daemon

---

## Client Libraries

### Go Client

#### Installation

```bash
go get github.com/stain-win/gaia/libs/go/client
```

#### Basic Usage

```go
package main

import (
    "context"
    "log"
    "os"
    
    "github.com/stain-win/gaia/libs/go/client"
)

func main() {
    // Configure client
    cfg := client.Config{
        Address:        "localhost:50051",
        CACertFile:     "./certs/ca.crt",
        ClientCertFile: "./certs/client.crt",
        ClientKeyFile:  "./certs/client.key",
    }

    // Connect
    gaiaClient, err := client.NewClient(cfg)
    if err != nil {
        log.Fatalf("Failed to connect: %v", err)
    }
    defer gaiaClient.Close()

    // Fetch a single secret
    secret, err := gaiaClient.GetSecret(context.Background(), "production", "api_key")
    if err != nil {
        log.Fatalf("Failed to get secret: %v", err)
    }
    log.Printf("API Key: %s", secret)
}
```

#### Load Environment Variables

Replace your `.env` files:

```go
func main() {
    gaiaClient, _ := client.NewClient(cfg)
    defer gaiaClient.Close()

    // Load every secret this client can list into the environment
    if err := gaiaClient.LoadEnv(context.Background()); err != nil {
        log.Fatalf("Failed to load environment: %v", err)
    }

    // Now use standard environment variables
    dbURL := os.Getenv("DATABASE_URL")
    apiKey := os.Getenv("API_KEY")
    
    // Your app continues normally...
}
```

Variables are named after the secret key (uppercase, hyphens → underscores). Pass
`client.LoadEnvOptions{Prefix: "GAIA", UseNamespace: true}` for `GAIA_NAMESPACE_KEY`.

#### API Reference

```go
// Connect to Gaia daemon
func NewClient(cfg Config) (*Client, error)

// Get a single secret
func (c *Client) GetSecret(ctx context.Context, namespace, id string) (string, error)

// Get all secrets of this client and the common ones (optionally one namespace)
func (c *Client) ListSecrets(ctx context.Context, namespace ...string) (map[string]map[string]string, error)

// Load secrets into environment
func (c *Client) LoadEnv(ctx context.Context, opts ...LoadEnvOptions) error

// Close connection
func (c *Client) Close() error
```

### JavaScript/TypeScript Client

#### Installation

```bash
npm install @stain-win/gaia-client
```

#### Basic Usage (TypeScript)

```typescript
import { createClient } from '@stain-win/gaia-client';

async function main() {
  // Connect to Gaia
  const client = await createClient({
    address: 'localhost:50051',
    caCertFile: './certs/ca.crt',
    clientCertFile: './certs/client.crt',
    clientKeyFile: './certs/client.key'
  });

  try {
    // Fetch a secret
    const apiKey = await client.getSecret('production', 'api_key');
    console.log('API Key:', apiKey);

    // Get all secrets of this client, and the common ones
    const secrets = await client.listSecrets();
    console.log('Secrets:', secrets);

  } finally {
    await client.close();
  }
}

main();
```

#### Load Environment Variables

```typescript
import { createClient } from '@stain-win/gaia-client';

const client = await createClient({ /* config */ });

// Load all secrets into process.env
await client.loadEnv();

// Access as environment variables
const dbUrl = process.env.DATABASE_URL;
const apiKey = process.env.API_KEY;

// Or keep the names `gaia exec` uses: GAIA_PRODUCTION_DATABASE_URL
await client.loadEnv({ prefix: 'GAIA', useNamespace: true });
```

#### Express.js Integration

```typescript
import express from 'express';
import { createClient } from '@stain-win/gaia-client';

const app = express();

// Initialize Gaia client on startup
const gaiaClient = await createClient({
  address: process.env.GAIA_ADDRESS || 'localhost:50051',
  caCertFile: './certs/ca.crt',
  clientCertFile: './certs/client.crt',
  clientKeyFile: './certs/client.key'
});

// Load secrets
await gaiaClient.loadEnv();

// Use in routes
app.get('/api/data', async (req, res) => {
  const dbUrl = process.env.DATABASE_URL;
  // ... use the secret
});

// Cleanup on shutdown
process.on('SIGTERM', async () => {
  await gaiaClient.close();
  process.exit(0);
});

app.listen(3000);
```

#### API Reference

```typescript
// Create and connect client
async function createClient(config: GaiaClientConfig): Promise<GaiaClient>

class GaiaClient {
  // Connect to daemon
  async connect(): Promise<void>
  
  // Get a single secret
  async getSecret(namespace: string, id: string): Promise<string>
  
  // Get all secrets of this client and the common ones (all or one namespace)
  async listSecrets(namespace?: string): Promise<SecretsMap>
  
  // Load secrets into process.env
  async loadEnv(options?: LoadEnvOptions): Promise<void>
  
  // Close connection
  async close(): Promise<void>
}
```

#### Configuration

```typescript
interface GaiaClientConfig {
  address: string;              // Required: "localhost:50051"
  caCertFile?: string;         // Required for mTLS
  clientCertFile?: string;     // Required for mTLS
  clientKeyFile?: string;      // Required for mTLS
  timeout?: number;            // Optional: default 5000ms
  insecure?: boolean;          // Optional: dev only, default false
}
```

---

### Rust Client

#### Installation

```bash
cargo add gaia-client
cargo add tokio --features full
```

`cargo add` picks the newest release. While Gaia is at 0.0.x, Cargo treats every
release as incompatible with the last, so run it again to upgrade.

#### Basic Usage

```rust
use gaia_client::{GaiaClient, GaiaClientConfig};

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    // Configure client
    let config = GaiaClientConfig::new(
        "localhost:50051",
        "/etc/gaia/certs/ca.crt",
        "/etc/gaia/certs/client.crt",
        "/etc/gaia/certs/client.key",
    );

    // Connect to Gaia daemon
    let mut client = GaiaClient::connect(config).await?;

    // Fetch a secret
    let secret = client.get_secret("production", "database_url").await?;
    println!("Database URL: {}", secret.value);

    // Get all secrets of this client, and the common ones
    let secrets = client.list_secrets(None).await?;
    for namespace in secrets {
        println!("Namespace: {}", namespace.name);
        for secret in namespace.secrets {
            println!("  {}: {}", secret.id, secret.value);
        }
    }

    Ok(())
}
```

#### Configuration from Environment

```rust
use gaia_client::GaiaClientConfig;

// Reads from environment variables:
// - GAIA_SERVER_ADDRESS (default: "localhost:50051")
// - GAIA_CA_CERT (default: "/etc/gaia/certs/ca.crt")
// - GAIA_CLIENT_CERT (default: "/etc/gaia/certs/client.crt")
// - GAIA_CLIENT_KEY (default: "/etc/gaia/certs/client.key")
let config = GaiaClientConfig::from_env();

let mut client = GaiaClient::connect(config).await?;
```

#### Error Handling

```rust
use gaia_client::GaiaError;
use tonic::Code; // cargo add tonic@0.11

match client.get_secret("production", "api_key").await {
    Ok(secret) => println!("API Key: {}", secret.value),
    Err(GaiaError::StatusError(status)) => match status.code() {
        Code::FailedPrecondition => eprintln!("Daemon is locked. Unlock it first."),
        Code::NotFound => eprintln!("No such secret in that namespace"),
        Code::PermissionDenied => eprintln!("The client's policy does not allow it"),
        _ => eprintln!("Error: {}", status),
    },
    Err(e) => eprintln!("Error: {}", e),
}
```

#### API Reference

```rust
// Connect to Gaia daemon
pub async fn connect(config: GaiaClientConfig) -> Result<GaiaClient>

// Get a single secret
pub async fn get_secret(&mut self, namespace: &str, id: &str) -> Result<Secret>

// Get all secrets of this client and the common ones (optionally one namespace)
pub async fn list_secrets(&mut self, namespace: Option<String>) -> Result<Vec<Namespace>>

// Load them into the environment
pub async fn load_env(&mut self, options: Option<LoadEnvOptions>) -> Result<()>
```

#### Actix Web Integration

```rust
use actix_web::{web, App, HttpServer};
use gaia_client::{GaiaClient, GaiaClientConfig};
use std::sync::Mutex;

struct AppState {
    gaia_client: Mutex<GaiaClient>,
}

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    // Initialize Gaia client
    let config = GaiaClientConfig::from_env();
    let gaia_client = GaiaClient::connect(config).await
        .expect("Failed to connect to Gaia");

    let app_state = web::Data::new(AppState {
        gaia_client: Mutex::new(gaia_client),
    });

    HttpServer::new(move || {
        App::new()
            .app_data(app_state.clone())
            .route("/api/secret", web::get().to(get_secret))
    })
    .bind(("127.0.0.1", 8080))?
    .run()
    .await
}

async fn get_secret(state: web::Data<AppState>) -> String {
    let mut client = state.gaia_client.lock().unwrap();
    match client.get_secret("production", "api_key").await {
        Ok(secret) => secret.value,
        Err(e) => format!("Error: {}", e),
    }
}
```

---

## CLI Reference

### Setup & Updates

```bash
# Interactive setup wizard (recommended for first-time users)
gaia setup

# Check for updates
gaia update

# Download, verify, and install the latest release.
# Verifies the archive's SHA-256 against checksums.txt AND authenticates
# checksums.txt against its sigstore signature (pinned to this repository's
# GitHub Actions identity) before installing.
gaia update --install

# Skip signature verification (NOT recommended; e.g. sigstore outage)
gaia update --install --skip-signature

# Show version with build info
gaia version
```

### Daemon Management

```bash
# Start daemon (foreground)
gaia start

# Start with custom config
gaia start --config /etc/gaia/gaia-config.yaml

# Check daemon status
gaia status

# Lock daemon
gaia lock

# Unlock daemon
gaia unlock
# Enter passphrase when prompted

# Stop daemon
gaia stop
```

### Initialization

```bash
# Initialize database (first time)
gaia init

# Initialize with custom path
gaia init --db-file /var/lib/gaia/gaia.db
```

### Certificate Management

```bash
# Generate CA, server, and client certificates
# Uses directory from config file or OS-specific default:
#   - Linux:   /etc/gaia/certs
#   - macOS:   ~/Library/Application Support/Gaia/certs
#   - Windows: %APPDATA%\Gaia\certs
gaia certs generate

# Override with custom directory
gaia certs generate --output-dir ./certs

# Generate only specific cert type
gaia certs create-ca
gaia certs create-server localhost
gaia certs create-client myapp

# Create an ADMIN client certificate (carries the "gaia-admin" OU marker,
# required to call the privileged admin API — see Security section)
gaia certs create-client gaia_client --admin
```

### Client Management

```bash
# Register a new client; give each client its own directory for its certificates
gaia clients register <client-name> -o ./<client-name>-creds
```

`gaia policy list` shows the registered clients that have a policy.

Revoke a client with `gaia clients revoke <client-name>`. It asks you to type `yes`;
without a terminal it needs `--yes`. The daemon's client API then refuses the client's
certificate. The daemon keeps its secrets and policy, and keeps its name taken, so the
name cannot be registered again. A name that is also in `tls.admin_common_names` (by
default: `gaia_client`) keeps its admin access until it is taken out of that list and the
daemon is restarted.

### Policy Management

```bash
# List all policies
gaia policy list

# Get policy for a client
gaia policy get <client-name>

# Set policy from JSON file
gaia policy set <client-name> <policy-file>

# Delete a policy
gaia policy delete <client-name>

# Validate policy file
gaia policy validate <policy-file>
```

**Example Policy File:**
```json
{
  "client_name": "myapp",
  "rules": [
    {
      "path": "common/*",
      "capabilities": ["read", "list"],
      "description": "Read common secrets"
    },
    {
      "path": "myapp/*",
      "capabilities": ["read", "write", "delete", "list"],
      "description": "Full access to own namespace"
    }
  ]
}
```

See `examples/policy-*.json` for more policy examples.

### Secret Management

Individual secrets are created, viewed, and deleted **interactively in the TUI**
(`gaia` → **Manage Data**). From the command line, secrets are managed in bulk or
consumed by applications:

```bash
# Bulk-create secrets from a JSON file
gaia secrets import secrets.json

# Seed secrets at startup in local dev mode (YAML)
gaia dev --seed seed.yaml

# Read secrets back by exporting them (JSON or YAML)
gaia secrets export --client web-app --format yaml

# Inject secrets into a process as environment variables (no files on disk)
gaia exec -- node server.js
```

> The interactive TUI is the primary tool for day-to-day add/view/delete of
> individual records. For automation, prefer `secrets import` / `secrets export`
> and `gaia exec`. See [Bulk Import/Export](#bulk-importexport) below for details.

### Execute Commands with Secrets

The `gaia exec` command allows you to run any command with secrets automatically injected as environment variables. This is perfect for replacing `.env` files and ensuring secrets are never written to disk.

```bash
# Execute a command with secrets injected
gaia exec -- <command> [args...]

# Examples
gaia exec -- node server.js
gaia exec -- python app.py
gaia exec -- ./my-binary --flag value
gaia exec -- npm run start
```

**How It Works:**

1. Gaia fetches the **common** secrets, and the own secrets of the client whose certificate the configuration names
2. Converts them to environment variables with the format: `GAIA_NAMESPACE_KEY`
3. Replaces the current process with your command

**Environment Variable Format:**

Common secrets are transformed into environment variables:

```
common/production/database_url  →  GAIA_PRODUCTION_DATABASE_URL
common/staging/api_key          →  GAIA_STAGING_API_KEY
common/third-party/stripe_key   →  GAIA_THIRD_PARTY_STRIPE_KEY
```

For a program that expects plain names, drop both parts. This runs `app.js` with
`DATABASE_URL` instead of `GAIA_PRODUCTION_DATABASE_URL`:

```bash
gaia exec -n production --strip-prefix --no-namespace -- node app.js
```

If two secrets would get the same name, the command does not run.

**Example Use Case:**

```bash
# Instead of using .env files:
# DATABASE_URL=postgres://...
# API_KEY=secret123
# node app.js

# Use gaia exec:
cat > secrets.json <<'EOF'
{"common":{"production":{"database-url":"postgres://...","api-key":"secret123"}}}
EOF
gaia secrets import secrets.json && rm secrets.json
gaia exec -- node app.js

# Your app.js can now use:
# const dbUrl = process.env.GAIA_PRODUCTION_DATABASE_URL;
# const apiKey = process.env.GAIA_PRODUCTION_API_KEY;
```

**Benefits:**

✅ **No `.env` files** - Secrets never written to disk  
✅ **Automatic updates** - Changes reflected immediately  
✅ **Secure** - Uses mTLS authentication  
✅ **Simple** - Works with any command or script  
✅ **Audited** - All secret access logged  

**Integration Example (Node.js):**

```javascript
// app.js
const dbUrl = process.env.GAIA_PRODUCTION_DATABASE_URL;
const apiKey = process.env.GAIA_PRODUCTION_API_KEY;

if (!dbUrl || !apiKey) {
  console.error('Required secrets not found');
  process.exit(1);
}

// Use secrets...
```

Run with:
```bash
gaia exec -- node app.js
```

### Bulk Import/Export

```bash
# Export all secrets to JSON
gaia secrets export > backup.json

# Export all secrets to YAML
gaia secrets export --format yaml > backup.yaml

# Export secrets for a specific client
gaia secrets export --client myapp > myapp-secrets.json

# Export secrets from a specific namespace
gaia secrets export --client myapp --namespace production > prod-secrets.json

# Import secrets from a file
gaia secrets import backup.json

# Import with overwrite (update existing secrets)
gaia secrets import --overwrite backup.json
```

Client names, namespaces and secret keys in the file must be 1-63 lowercase
letters, digits, hyphens or underscores, starting and ending with a letter or
digit. If one name breaks the rule, the import lists it and writes nothing.

**Common Use Cases:**

```bash
# Daily backup
gaia secrets export > /backup/gaia-backup-$(date +%Y%m%d).json

# Migrate to new instance
gaia secrets export > export.json
scp export.json new-server:/tmp/
# On new server: register each client in the file first, then import.
# The export holds secrets only, not clients, certificates or policies; to move
# everything, copy the database and the certificates directory instead.
gaia secrets import /tmp/export.json

# Clone environment (production → staging)
gaia secrets export --client myapp --namespace production > prod.json
sed 's/"production"/"staging"/g' prod.json > staging.json
gaia secrets import staging.json

# Encrypted backup
gaia secrets export | gpg -e -r admin@company.com > backup.json.gpg
# Restore:
gpg -d backup.json.gpg | gaia secrets import /dev/stdin
```

**Export Format:**
```json
{
  "client-name": {
    "namespace": {
      "secret-key": "secret-value"
    }
  }
}
```

### State Management

```bash
# Get current status
gaia status

# Backup database
cp /var/lib/gaia/gaia.db /backup/gaia-$(date +%Y%m%d).db
```

---

## Configuration

Gaia uses a YAML configuration file with sensible OS-specific defaults.

### Config File Locations

| OS      | Default Path                                      |
|---------|--------------------------------------------------|
| Linux   | `/etc/gaia/gaia-config.yaml`                     |
| macOS   | `~/Library/Application Support/Gaia/gaia-config.yaml` |
| Windows | `%APPDATA%\Gaia\gaia-config.yaml`                |

### Data & Certificate Paths

| Resource     | Linux              | macOS                                    | Windows              |
|-------------|--------------------|-----------------------------------------|---------------------|
| Database    | `/var/lib/gaia/gaia.db` | `~/Library/Application Support/Gaia/gaia.db` | `%APPDATA%\Gaia\gaia.db` |
| Certificates| `/etc/gaia/certs/` | `~/Library/Application Support/Gaia/certs/` | `%APPDATA%\Gaia\certs\` |
| Logs        | `/var/log/gaia/gaia.log` | `~/Library/Logs/Gaia/gaia.log` | `%APPDATA%\Gaia\gaia.log` |

### Full Configuration Reference

```yaml
# Daemon settings
daemon:
  # Default: 127.0.0.1:50051 (localhost only). Exposing the daemon on the
  # network is an explicit opt-in — set "0.0.0.0:50051" and firewall it.
  listen_addr: "127.0.0.1:50051"   # Address:port for gRPC server
  db_file: "/var/lib/gaia/gaia.db" # BoltDB database file path
  timeout: 10s                     # Server operation timeout

# Logging settings
log:
  file_path: "/var/log/gaia/gaia.log"
  max_size_mb: 10         # Rotate at this size
  max_backups: 5          # Keep this many old files
  max_age_days: 7         # Delete files older than this
  level: "info"           # debug, info, warn, error

# TLS/mTLS settings
tls:
  certs_directory: "/etc/gaia/certs"  # Where certificates are stored
  ca_cert: "ca.crt"                   # CA certificate filename
  server_cert: "server.crt"           # Server certificate filename
  server_key: "server.key"            # Server private key filename
  key_algorithm: "ECDSA"              # ECDSA or RSA
  key_size: "P256"                    # P256, P384, P521 (ECDSA) or 2048, 3072, 4096 (RSA)
  cert_expiry_days: 365               # Certificate validity period
  ca_expiry_days: 3650                # Root CA validity (falls back to 10x cert_expiry_days)
  # Certificate CNs allowed to call the privileged admin API, in addition to
  # any certificate carrying the "gaia-admin" OU marker (stamped by
  # 'gaia init' / 'gaia certs create-client --admin'). Set [] for OU-only.
  admin_common_names:
    - "gaia_client"

# Client timeouts
grpc_client_timeout: 5s      # Timeout for CLI/TUI operations
gaia_tui_tick_interval: 2s   # TUI status refresh interval

# Client certificate files (for CLI/TUI authentication)
gaia_client_cert_file: "gaia_client.crt"
gaia_client_key_file: "gaia_client.key"

# Audit logging (see Audit Logging section for details)
audit:
  enabled: false
```

### Environment Variable Overrides

Environment variables override config file settings:

```bash
# Daemon settings
export GAIA_LISTEN_ADDR="0.0.0.0:50051"
export GAIA_DB_FILE="/var/lib/gaia/gaia.db"
export GAIA_DAEMON_TIMEOUT="10s"

# Logging
export GAIA_LOG_FILE="/var/log/gaia/gaia.log"
export GAIA_LOG_LEVEL="debug"

# TLS
export GAIA_CERTS_DIR="/etc/gaia/certs"

# Timeouts
export GAIA_CLIENT_TIMEOUT="5s"
```

### Custom Config File

Use `--config` flag with any command:

```bash
# Use custom config
gaia --config /path/to/config.yaml start
gaia --config /path/to/config.yaml certs generate
gaia --config /path/to/config.yaml init
```

---

## Audit Logging

Gaia provides comprehensive audit logging following HashiCorp Vault's best practices. All secret operations are logged with structured data, and sensitive values are automatically HMAC-hashed to prevent data leakage.

### Features

- **Structured Logging** - JSON format following Who, What, When, Where pattern
- **Sensitive Data Protection** - Automatic HMAC-SHA256 hashing of secrets
- **Multiple Backends** - File, Internal (BoltDB), or Webhook
- **Asynchronous** - Non-blocking operation, won't slow down requests
- **Request/Response Tracking** - Correlate requests with their outcomes

### Configuration

Enable audit logging in your `gaia-config.yaml`:

```yaml
audit:
  # Enable audit logging
  enabled: true
  
  # HMAC key for hashing sensitive values (CHANGE THIS!)
  hmac_key: "your-secure-random-key-here"
  
  # Log incoming requests
  log_request: true
  
  # Log outgoing responses
  log_response: true
  
  # Configure one or more backends
  backends:
    # File backend - JSON lines to file or stdout
    - type: "file"
      path: "/var/log/gaia/audit.log"
      options:
        max_size_mb: 100      # Rotate at 100MB
        max_backups: 10       # Keep 10 old files
        max_age_days: 90      # Keep for 90 days
```

### Backend Types

#### File Backend (Recommended for Docker/ELK/Splunk)

Writes JSON lines to a file or stdout. Perfect for:
- Docker container logging
- ELK Stack integration
- Splunk ingestion
- CloudWatch Logs

```yaml
backends:
  # Write to file with rotation
  - type: "file"
    path: "/var/log/gaia/audit.log"
    options:
      max_size_mb: 100
      max_backups: 10
      max_age_days: 90
  
  # Or write to stdout (great for Docker)
  - type: "file"
    path: "-"  # "-" means stdout
```

#### Internal Backend (Default/Simple)

Stores audit entries in BoltDB alongside your secrets. Good for:
- Simple deployments
- Small-scale usage
- Built-in retention management

```yaml
backends:
  - type: "internal"
    options:
      retention_days: 30  # Auto-cleanup after 30 days
```

#### Webhook Backend (SIEM Integration)

Sends audit entries to an HTTP endpoint in real-time. Ideal for:
- Security Information and Event Management (SIEM)
- Custom security dashboards
- Real-time alerting

```yaml
backends:
  - type: "webhook"
    path: "https://siem.example.com/gaia/audit"
    options:
      rate_limit_per_sec: 100   # Max requests per second
      timeout_seconds: 10       # Request timeout
      headers: '{"Authorization": "Bearer YOUR_TOKEN"}'
```

### Audit Entry Format

Each audit entry contains:

```json
{
  "type": "request",
  "time": "2024-01-15T10:30:00.123456789Z",
  "auth": {
    "client_identity": "webapp-prod",
    "client_type": "client"
  },
  "request": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "operation": "/gaia.GaiaClient/GetSecret",
    "path": "webapp-prod/production/database_url",
    "namespace": "production",
    "remote_addr": "10.0.1.50:45678"
  }
}
```

Response entries include additional fields:

```json
{
  "type": "response",
  "time": "2024-01-15T10:30:00.125000000Z",
  "auth": {
    "client_identity": "webapp-prod"
  },
  "request": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "operation": "/gaia.GaiaClient/GetSecret"
  },
  "response": {
    "success": true,
    "status_code": 0
  }
}
```

### Sensitive Data Protection

Gaia automatically protects sensitive data in audit logs:

1. **Secret Values** - Never logged, HMAC-hashed if referenced
2. **Passphrases** - Never logged
3. **Private Keys** - Never logged
4. **API Keys/Tokens** - HMAC-hashed

Example of redacted data:
```json
{
  "request": {
    "data": {
      "namespace": "production",
      "secret_id": "database_url",
      "value": "hmac-sha256:a1b2c3d4e5f6..."
    }
  }
}
```

### Multiple Backends

You can configure multiple backends for redundancy:

```yaml
audit:
  enabled: true
  backends:
    # Primary: File for ELK
    - type: "file"
      path: "/var/log/gaia/audit.log"
    
    # Secondary: Internal for local queries
    - type: "internal"
      options:
        retention_days: 7
    
    # Tertiary: SIEM webhook
    - type: "webhook"
      path: "https://siem.example.com/gaia"
```

### Best Practices

1. **Always Change HMAC Key** - Use a unique, random key in production
2. **Monitor Log Volume** - Adjust retention based on usage
3. **Secure Log Files** - Set proper file permissions (600)
4. **Rate Limit Webhooks** - Prevent overwhelming external systems
5. **Correlate by Request ID** - Match requests to responses
6. **Regular Review** - Periodically review audit logs for anomalies

---

## Production Deployment

### Automated Deployment with Ansible (Recommended)

For automated, repeatable deployments, use the included Ansible playbook:

```bash
cd deploy/ansible

# Install required Ansible collections
ansible-galaxy install -r requirements.yml

# Edit inventory with your server details
nano inventories/production/hosts.yml

# Run the playbook
ansible-playbook -i inventories/production/hosts.yml site.yml
```

The Ansible playbook handles:
- ✅ Binary download and installation
- ✅ System user and directory creation
- ✅ mTLS certificate generation
- ✅ Configuration file deployment
- ✅ Systemd service setup
- ✅ Firewall configuration (optional)
- ✅ Automated backup setup
- ✅ Log rotation

See [deploy/ansible/README.md](deploy/ansible/README.md) for detailed documentation.

### Manual System Service Setup (Linux)

#### 1. Create User and Directories

```bash
# Create dedicated user
sudo groupadd --system gaia
sudo useradd --system --gid gaia --no-create-home --shell /bin/false gaia

# Create directories
sudo mkdir -p /etc/gaia/certs
sudo mkdir -p /var/lib/gaia
sudo mkdir -p /var/log/gaia

# Set ownership
sudo chown -R gaia:gaia /etc/gaia
sudo chown -R gaia:gaia /var/lib/gaia
sudo chown -R gaia:gaia /var/log/gaia
sudo chmod 0750 /etc/gaia /var/lib/gaia /var/log/gaia
```

#### 2. Create Configuration

```bash
sudo nano /etc/gaia/gaia-config.yaml
```

```yaml
daemon:
  # The default is 127.0.0.1 (localhost only). A server that remote clients
  # connect to needs 0.0.0.0 — pair it with firewall rules for your client IPs.
  listen_addr: "0.0.0.0:50051"
  db_file: "/var/lib/gaia/gaia.db"
  timeout: 10s

log:
  file_path: "/var/log/gaia/gaia.log"
  level: "info"

tls:
  certs_directory: "/etc/gaia/certs"
  cert_expiry_days: 365
```

#### 3. Generate Certificates

```bash
# With config file, certs go to /etc/gaia/certs automatically
sudo -u gaia gaia certs generate --config /etc/gaia/gaia-config.yaml
```

#### 4. Initialize Database

```bash
sudo -u gaia gaia init --config /etc/gaia/gaia-config.yaml
```

#### 5. Create Systemd Service

```bash
sudo nano /etc/systemd/system/gaia.service
```

```ini
[Unit]
Description=Gaia Secrets Management Daemon
Documentation=https://github.com/stain-win/gaia
After=network.target

[Service]
Type=simple
User=gaia
Group=gaia
ExecStart=/usr/local/bin/gaia start --config /etc/gaia/gaia-config.yaml
Restart=on-failure
RestartSec=5s
WorkingDirectory=/var/lib/gaia

# Security hardening (abridged — see below for the full unit)
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/var/lib/gaia /etc/gaia /var/log/gaia
NoNewPrivileges=true
LimitNOFILE=65536

# Logging
StandardOutput=journal
StandardError=journal
SyslogIdentifier=gaia

[Install]
WantedBy=multi-user.target
```

> **Tip:** the repository ships a fully hardened unit (capability bounding,
> syscall filtering, kernel protections, and more) at
> [`deploy/systemd/gaia.service`](deploy/systemd/gaia.service) — prefer copying
> that file over typing the abridged version above. It unlocks the daemon from
> `/etc/gaia/passphrase` at every start, so write the master passphrase to that file
> first (owner `gaia`, mode `0600`):
>
> ```bash
> sudo cp deploy/systemd/gaia.service /etc/systemd/system/gaia.service
> ```

#### 6. Enable and Start

```bash
sudo systemctl daemon-reload
sudo systemctl enable gaia
sudo systemctl start gaia

# Check status
sudo systemctl status gaia

# View logs
sudo journalctl -u gaia -f
```

### Unlocking on Boot

**Important:** The daemon starts in a **locked state** for security. You must unlock it after each restart,
unless it reads the passphrase from a file.

**Option 1: Manual Unlock**
```bash
# After boot
sudo -u gaia gaia unlock --config /etc/gaia/gaia-config.yaml
```

**Option 2: Passphrase file** (unattended; the file is as sensitive as the passphrase)

Set `GAIA_PASSPHRASE_FILE` in the unit, as [`deploy/systemd/gaia.service`](deploy/systemd/gaia.service) does.
The file must belong to the service user with mode `0600`.

**Option 3: Auto-unlock via TUI**
```bash
# Use the TUI to unlock
gaia
# Select "Unlock Gaia"
```

### Backup Strategy

```bash
# Daily backup script
#!/bin/bash
BACKUP_DIR="/backup/gaia"
mkdir -p $BACKUP_DIR

# Lock daemon (optional, for consistency)
gaia lock

# Backup encrypted database
cp /var/lib/gaia/gaia.db "$BACKUP_DIR/gaia-$(date +%Y%m%d).db"

# Backup certificates
tar -czf "$BACKUP_DIR/certs-$(date +%Y%m%d).tar.gz" /etc/gaia/certs

# Unlock daemon
gaia unlock

# Keep only last 30 days
find $BACKUP_DIR -name "gaia-*.db" -mtime +30 -delete
find $BACKUP_DIR -name "certs-*.tar.gz" -mtime +30 -delete
```

### Monitoring

```bash
# Check daemon health
watch -n 5 'gaia status'

# Monitor logs
sudo journalctl -u gaia -f

# Check resource usage
ps aux | grep gaia
```

### Security Best Practices

1. **Strong Passphrase** - Use a long, random master passphrase
2. **File Permissions** - Ensure database and certs are readable only by gaia user
3. **Network Security** - Use firewall rules to restrict gRPC port access
4. **Regular Backups** - Backup encrypted database daily
5. **Certificate Rotation** - Rotate client certificates periodically
6. **Audit Logs** - Monitor audit logs for suspicious activity
7. **Keep Locked** - Lock daemon when not actively used

---

## Architecture & Security

### Encryption

**At Rest:**
- Algorithm: **AES-256-GCM**
- Key Derivation: **scrypt** (N=2^17, r=8, p=1; unsafe dev mode uses N=2^15)
- Master Key: Derived from user passphrase
- Validation: SHA-256 hash of derived key stored for verification (constant-time compare)

**In Transit:**
- Protocol: **gRPC over mTLS**
- TLS Version: **TLS 1.3 required** (older versions are refused)
- Cipher Suites: Modern, secure defaults
- Certificate Validation: Mutual authentication required

**Certificates:**
- Root CA: RSA-4096, self-signed, generated by Gaia
- Server: RSA-2048; Clients: ECDSA P-256
- Admin certificates carry the `gaia-admin` OU marker (see below)

### Authentication

**Client Authentication:**
- **mTLS (Mutual TLS)** - Client must present valid certificate
- **Certificate CN** - Client identity derived from Common Name
- **CA Verification** - All certificates signed by Gaia's CA
- **Registration enforced** - Unregistered and revoked clients are rejected on
  every client API request, before any handler runs. Revocation does not remove
  admin access

**Admin vs. Application Clients:**
- The privileged admin API (secrets CRUD, client registration, policies,
  password rotation) only accepts certificates carrying the `gaia-admin`
  OU marker or a CN listed in `tls.admin_common_names`
- Certificates issued to application clients via `gaia clients register`
  never carry the marker — a registered client cannot call admin operations

**Access Control:**
- Per-client policies (read/write/delete/list capabilities on path patterns),
  checked for single reads and for listings, `gaia exec` included
- The default policy grants a client read and list on its own namespaces and on
  "common"; `gaia clients register --policy` narrows it
- No authentication = no access

### Database

- **Storage Engine:** BoltDB (embedded key-value store)
- **File Format:** Single encrypted file
- **Key Structure:** `client\x00namespace\x00key` (null-byte delimited)
- **Atomic Operations:** ACID guarantees via BoltDB transactions

### Lock/Unlock Mechanism

**Locked State:**
- Master key **NOT** in memory
- Database reads/writes fail
- Minimal attack surface
- Ideal for long-term storage

**Unlocked State:**
- Master key in memory (encrypted in-process)
- Secrets can be accessed
- Should be locked when not in use

**Unlock Process:**
1. User provides passphrase
2. Derive key using scrypt
3. Verify against stored hash
4. Load key into memory if valid
5. Database becomes accessible

### Threat Model

**Protected Against:**
- ✅ Unauthorized network access (mTLS, loopback-only default bind)
- ✅ Database theft (encrypted at rest)
- ✅ Weak passwords (scrypt key derivation)
- ✅ Plaintext secrets in memory (when locked)
- ✅ Client impersonation (certificate validation)
- ✅ Privilege escalation by registered clients (admin API requires admin certificate)
- ✅ Tampered release binaries (`gaia update` verifies sigstore signature + checksum)

**Not Protected Against:**
- ❌ Root/admin access to server (game over)
- ❌ Memory dumps when unlocked (master key in RAM)
- ❌ Compromised passphrase (use strong passphrases!)
- ❌ Physical access to server (encrypt filesystem)

**Use With:**
- Full disk encryption (LUKS, BitLocker)
- Strong passphrases (25+ chars)
- Limited user permissions
- Regular security updates

---

## Building from Source

### Prerequisites

- **Go 1.26+** - [Install Go](https://go.dev/doc/install)
- **protoc** - Protocol Buffer compiler
  ```bash
  # macOS
  brew install protobuf
  
  # Ubuntu/Debian
  sudo apt install protobuf-compiler
  
  # Verify
  protoc --version
  ```

### Build Steps

```bash
# Clone repository
git clone https://github.com/stain-win/gaia.git
cd gaia

# Install Go dependencies
go mod download

# Generate protobuf code
make protoc

# Build main binary
make build

# Binary will be in ./bin/gaia
./bin/gaia version
```

### Build All Platforms

```bash
# Build for all supported platforms
make cross-build

# Binaries in ./bin/
ls -lh bin/
# gaia-darwin-amd64
# gaia-darwin-arm64
# gaia-linux-amd64
# gaia-linux-arm64
# gaia-windows-amd64.exe
```

### Build Client Libraries

```bash
# Go client library
make protoc-client-go

# JavaScript/TypeScript client
make build-js-client

# Rust client (proto only)
make protoc-client-rust
```

### Development

```bash
# Run tests
make test

# Run with race detector
go run -race apps/gaia/main.go

# Format code
go fmt ./...

# Lint code
golangci-lint run
```

### Regenerating the Demo GIF

The demo at the top of this README is generated with
[charmbracelet/vhs](https://github.com/charmbracelet/vhs) from a scripted
"tape". After building the binary, regenerate it from the repo root:

```bash
make build                 # produce ./bin/gaia (the tape puts it on PATH)
vhs demo/gaia-demo.tape    # writes demo/gaia-demo.gif
```

Edit `demo/gaia-demo.tape` to change the recorded flow, timing, or theme.

---

## Contributing

Contributions are welcome! Here's how to get started:

### Development Setup

1. Fork the repository
2. Clone your fork
3. Create a feature branch
4. Make your changes
5. Run tests
6. Submit a pull request

### Code Style

- Follow [Effective Go](https://go.dev/doc/effective_go)
- Use `gofmt` for formatting
- Add tests for new features
- Update documentation

### Areas for Contribution

- 🐛 Bug fixes
- 📚 Documentation improvements
- ✨ New features
- 🧪 Additional tests
- 🌍 Client libraries for other languages (Python, Rust, etc.)
- 🎨 TUI improvements

### Reporting Issues

Please include:
- Gaia version (`gaia version`)
- Operating system
- Steps to reproduce
- Expected vs actual behavior
- Relevant logs

---

## Roadmap

### v1.0 (Current)
- ✅ Core daemon functionality
- ✅ mTLS authentication
- ✅ AES-GCM encryption
- ✅ Go client library
- ✅ JavaScript/TypeScript client
- ✅ Interactive TUI
- ✅ CLI interface
- ✅ Systemd support

### v1.1 (Planned)
- [ ] Web UI (optional, for remote management)
- [ ] Secret versioning
- [ ] Audit log viewer in TUI
- [ ] Secret rotation helpers
- [ ] Python client library

### v2.0 (Future)
- [ ] Multi-user support with permissions
- [ ] Secret sharing between clients
- [ ] Dynamic secret generation
- [ ] Plugin system
- [ ] Kubernetes operator

### Community Requests
- YubiKey support for unlock (hardware token)
- LDAP/SSO integration
- Secret expiration policies
- Webhook notifications

---

## FAQ

**Q: Is Gaia production-ready?**  
A: Yes, for small teams and projects. It's been designed with security best practices and is suitable for production use in the right context.

**Q: How does Gaia compare to Vault?**  
A: Gaia is much simpler and lighter. If you need advanced features like dynamic secrets, plugins, or HA clustering, use Vault. If you want something simple and self-contained, use Gaia.

**Q: What happens if I forget my passphrase?**  
A: Your secrets are permanently inaccessible. There is no recovery mechanism by design. Backup your passphrase securely!

**Q: Can I use Gaia in Docker?**  
A: Yes! See `deploy/docker/` for example configurations.

**Q: Is there a hosted version?**  
A: No, Gaia is self-hosted only. Your secrets stay on your infrastructure.

**Q: How do I rotate secrets?**  
A: Update the secret value using TUI or CLI. Client applications will fetch the new value on next request.

**Q: Can I use Gaia with Kubernetes?**  
A: Yes, mount certificates as secrets and connect to Gaia daemon. A Kubernetes operator is planned for v2.0.

---

## License

This project is licensed under the **MIT License** - see the [LICENSE](LICENSE) file for details.

---

## Acknowledgments

- Inspired by HashiCorp Vault's security model
- Built with [gRPC](https://grpc.io/), [BoltDB](https://github.com/etcd-io/bbolt), and [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- Logo design: AI-generated

---

## Links

- **Repository:** https://github.com/stain-win/gaia
- **Issues:** https://github.com/stain-win/gaia/issues
- **Documentation:** See `/documentation/` folder
- **Client Libraries:**
  - Go: `/libs/go/`
  - JavaScript/TypeScript: `/libs/js/`

---

<p align="center">
  Made with ❤️ by developers, for developers
</p>

<p align="center">
  <a href="#table-of-contents">⬆ Back to Top</a>
</p>
