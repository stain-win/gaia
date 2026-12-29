---
title: "Quickstart"
description: "Install Gaia, start the daemon, register a client and fetch a secret over mTLS, from an empty directory."
---

# Quickstart

This quickstart takes about five minutes. It starts from an empty directory on Linux or macOS and ends with a secret fetched over mTLS by a registered client.

It uses Gaia's normal, safe mode: a strong passphrase, certificates issued by the daemon's own certificate authority, and a policy that limits what the client can read. None of the numbered steps uses dev mode, which has [a short section of its own](#local-dev-mode-not-for-production). Every command is written as `./gaia`, so an older `gaia` on your `PATH` cannot shadow the binary you download.

Each block below starts with `cd` and a `# Requires:` line, so it runs the same whether you paste it into a terminal or a script runs it on its own. Blocks share no shell state: a variable set in one block is not set in the next.

## 1. Create a working directory

```sh
cd ~
# Requires: none
mkdir -p gaia-quickstart
```

## 2. Download Gaia

The block downloads the release archive and its checksum file, checks the archive against the checksum, and extracts the `gaia` binary into the working directory.

```sh
cd ~/gaia-quickstart
# Requires: curl, tar
# step: download gaia=./gaia
VERSION=0.0.2
case "$(uname -s)" in
  Linux) OS=Linux ;;
  Darwin) OS=Darwin ;;
  *) echo "unsupported operating system: $(uname -s)" >&2; exit 1 ;;
esac
case "$(uname -m)" in
  x86_64) ARCH=x86_64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) echo "unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac
ARCHIVE="gaia_${VERSION}_${OS}_${ARCH}.tar.gz"
BASE_URL="https://github.com/stain-win/gaia/releases/download/v${VERSION}"
curl -fsSLO "${BASE_URL}/${ARCHIVE}"
curl -fsSLO "${BASE_URL}/checksums.txt"
awk -v f="${ARCHIVE}" '$2 == f' checksums.txt > archive.sha256
if command -v sha256sum >/dev/null 2>&1; then
  sha256sum -c archive.sha256
else
  shasum -a 256 -c archive.sha256
fi
tar -xzf "${ARCHIVE}" gaia
rm "${ARCHIVE}" checksums.txt archive.sha256
```

## 3. Check the version

`./gaia version` prints the release you downloaded. The first line of its output is shown under the block.

```sh
cd ~/gaia-quickstart
# Requires: ./gaia
./gaia version
```

```text
Gaia 0.0.2
```

## 4. Create the passphrase file

The passphrase unlocks the database that holds your secrets. This block writes 32 random bytes, base64-encoded, to `passphrase.txt` with mode `0600`. The daemon refuses a passphrase file that other users can read. The value is never printed and never appears on a command line.

```sh
cd ~/gaia-quickstart
# Requires: none
umask 077
head -c 32 /dev/urandom | base64 | tr -d '\n' > passphrase.txt
```

## 5. Write the configuration

Gaia reads `gaia-config.yaml` from the working directory. This one keeps everything under `./data` and listens on the loopback address only.

```sh
cd ~/gaia-quickstart
# Requires: none
cat > gaia-config.yaml <<'EOF'
daemon:
  listen_addr: 127.0.0.1:50651
  db_file: ./data/gaia.db
log:
  file_path: ./data/gaia.log
tls:
  certs_directory: ./data/certs
EOF
```

## 6. Initialize Gaia

`gaia init` creates the encrypted database and the certificate authority, the server certificate and the admin client certificate. `--auto-certs` generates them without prompting, which a script needs because it has no terminal. `gaia init` does not overwrite an existing database, and with `--auto-certs` it never replaces a certificate authority that is already there.

```sh
cd ~/gaia-quickstart
# Requires: ./gaia, passphrase.txt, gaia-config.yaml
./gaia init --passphrase-file passphrase.txt --auto-certs
```

## 7. Start the daemon

The daemon runs in the background. `--passphrase-file` unlocks the database before the daemon starts listening, so a reachable daemon is an unlocked one. The block polls `./gaia status` for up to 30 seconds and then prints the status. The last line of the output is shown under the block.

```sh
cd ~/gaia-quickstart
# Requires: ./gaia, passphrase.txt, gaia-config.yaml
nohup ./gaia start --passphrase-file passphrase.txt > start.log 2>&1 &
for i in $(seq 1 30); do
  if ./gaia status > /dev/null 2>&1; then break; fi
  sleep 1
done
./gaia status
```

```text
Gaia daemon status: unlocked
```

## 8. Register a client with a policy

A client is an identity for one application. Registering it issues a certificate whose common name is the client name. Registration alone lets a client read all of its own secrets and the common ones, so the policy file narrows what this client may do: read and list the secrets under `my-app/production`.

`-o ./creds` writes the client's certificate bundle to `./creds`: `ca.crt`, `my-app.crt` and `my-app.key`, with the key readable by you only.

```sh
cd ~/gaia-quickstart
# Requires: ./gaia
cat > policy.json <<'EOF'
{
  "client_name": "my-app",
  "rules": [
    {
      "path": "my-app/production/*",
      "capabilities": ["read", "list"],
      "description": "Read the production secrets of my-app"
    }
  ]
}
EOF
./gaia clients register my-app -o ./creds --policy policy.json --json
```

## 9. Import a secret

Import needs the client to exist, so it comes after registration. The file is written with mode `0600` and removed right after the import. Real secrets never stay on disk in plaintext; keep them in Gaia.

```sh
cd ~/gaia-quickstart
# Requires: ./gaia, creds/my-app.crt
umask 077
cat > secrets.json <<'EOF'
{"my-app":{"production":{"database_url":"postgres://quickstart:example@db:5432/app"}}}
EOF
./gaia secrets import secrets.json
rm secrets.json
```

## 10. Check the client's access

`gaia doctor --client my-app` checks the registered client rather than the admin identity, and reports whether the policy lets it list secrets. The last line of the output is shown under the block.

```sh
cd ~/gaia-quickstart
# Requires: ./gaia
./gaia doctor --client my-app
```

```text
[pass]  policy.access      my-app is permitted to list secrets
```

## 11. Fetch the secret as the client

`gaia exec` connects as the client named in its configuration, reads the client's secrets and injects each one into the environment of a command. A second configuration file points it at the client's certificate bundle instead of the admin certificates.

Secret names become environment variables as `GAIA_<NAMESPACE>_<ID>`, upper-cased, so `production/database_url` is `GAIA_PRODUCTION_DATABASE_URL`. The command prints the length of the value, not the value, and the output shown under the block is its last line.

```sh
cd ~/gaia-quickstart
# Requires: ./gaia, creds/my-app.key
cat > client-config.yaml <<'EOF'
daemon:
  listen_addr: 127.0.0.1:50651
tls:
  certs_directory: ./creds
gaia_client_cert_file: my-app.crt
gaia_client_key_file: my-app.key
EOF
./gaia -c client-config.yaml exec -- sh -c 'echo "database_url has ${#GAIA_PRODUCTION_DATABASE_URL} characters"'
```

```text
database_url has 41 characters
```

## What this proved

The last step proves that the client authenticated with its own certificate over mTLS and received its secrets from a locked-by-default daemon. `gaia exec` lists the client's secrets, and the daemon returns only the ones its policy grants `list` and `read` on. The same policy is checked when a client fetches a single secret.

## Stop the daemon

```text
./gaia stop
```

Run it from `~/gaia-quickstart`. The database and certificates stay in `./data`; start the daemon again with the command from step 7.

## Local dev mode, not for production

For work on your own machine, `gaia dev` replaces most of the setup above with one command. It is **not for production, and not for real secrets**: it accepts a weak passphrase, keeps everything in one directory, and a database it creates can never be used in normal mode. It asks for a passphrase, creates `./gaia-dev` with certificates and a database, starts the daemon and unlocks it:

```bash
./gaia dev
```

With `--seed` it also loads secrets from a YAML file, and registers the clients the file names:

```yaml
secrets:
  - client: my-app
    namespace: production
    key: database_url
    value: postgres://dev:dev@localhost:5432/app
```

A seeded client has no certificate yet. `./gaia -c gaia-dev/gaia-config.yaml certs create-client my-app`, run while the daemon is up, writes one into `gaia-dev/certs`. [`gaia dev`](/reference/cli/dev) lists every flag.

## Next

- [`gaia exec`](/reference/cli/exec) lists every flag of the command used in the last step.
- [`gaia doctor`](/reference/cli/doctor) lists every check and the machine-readable output.
