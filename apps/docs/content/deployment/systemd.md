---
title: "Deploy with systemd"
description: "Run Gaia as a systemd service on a Debian or Ubuntu host: a service user, a passphrase file, a hardened unit that unlocks on every start, and a registered client that reads a secret over mTLS."
---

# Deploy with systemd

This guide runs Gaia directly on a Linux host as a systemd service. It ends with an unlocked daemon that comes back unlocked after a restart, with nobody typing a passphrase, and a registered client that reads a secret over mTLS.

The commands target a Debian or Ubuntu host (`useradd`, `install`, `sudo`) and assume your account can run `sudo`. They create a service account named `gaia`, keep every Gaia file under `/etc/gaia`, `/var/lib/gaia` and `/var/log/gaia`, and listen on the loopback address only. Choose this guide over [Docker Compose](/deployment/docker-compose) when the machine has no Docker and the daemon should be an ordinary system service.

The passphrase never appears in a command line, in the unit file or in the journal. It lives in one file, `/etc/gaia/passphrase`, readable by the `gaia` account only, and the unit names only the path of that file.

Each block below starts with `cd` and a `# Requires:` line, so it runs the same whether you paste it into a terminal or a script runs it on its own. Blocks share no shell state: a variable set in one block is not set in the next.

## 1. Create a working directory

```sh
cd ~
# Requires: none
mkdir -p gaia-systemd
```

## 2. Download Gaia

The block downloads the Linux release archive for this machine's architecture and its checksum file, checks the archive against the checksum, and extracts the `gaia` binary into the working directory.

```sh
cd ~/gaia-systemd
# Requires: curl, tar
# step: download gaia=./gaia
VERSION=0.0.2
case "$(uname -m)" in
  x86_64) ARCH=x86_64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) echo "unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac
ARCHIVE="gaia_${VERSION}_Linux_${ARCH}.tar.gz"
BASE_URL="https://github.com/stain-win/gaia/releases/download/v${VERSION}"
curl -fsSLO "${BASE_URL}/${ARCHIVE}"
curl -fsSLO "${BASE_URL}/checksums.txt"
awk -v f="${ARCHIVE}" '$2 == f' checksums.txt > archive.sha256
sha256sum -c archive.sha256
tar -xzf "${ARCHIVE}" gaia
rm "${ARCHIVE}" checksums.txt archive.sha256
```

## 3. Install the binary

The unit starts `/usr/local/bin/gaia`, so the binary goes there, owned by root and executable by everyone. The line under the block is the first line of `gaia version`.

```sh
cd ~/gaia-systemd
# Requires: ./gaia, sudo
sudo install -m 0755 gaia /usr/local/bin/gaia
/usr/local/bin/gaia version
```

```text
Gaia 0.0.2
```

## 4. Create the service user and directories

The daemon runs as `gaia`, an account with no login shell and no password. `/etc/gaia` holds the passphrase and the certificates, `/var/lib/gaia` holds the encrypted database, and `/var/log/gaia` holds the log. All three belong to `gaia` and are closed to every other account (mode `0750`). The user is created only when it does not exist yet, so the block can run twice.

```sh
cd ~
# Requires: sudo
id -u gaia > /dev/null 2>&1 || sudo useradd --system --home-dir /var/lib/gaia --shell /usr/sbin/nologin gaia
sudo install -d -o gaia -g gaia -m 0750 /etc/gaia /var/lib/gaia /var/log/gaia
```

## 5. Create the passphrase file

The passphrase unlocks the database that holds your secrets. This block writes 32 random bytes, base64-encoded, straight into `/etc/gaia/passphrase`, owned by `gaia` with mode `0600`: the value travels through a pipe into `install` and is never echoed, never an argument and never in the journal. The block does nothing when the file already exists, so running it twice cannot replace the passphrase of a database you already created. The line under the block shows the mode and the owner.

Back this file up somewhere that is not this host, for example in your password manager. If you lose it, you lose the data: there is no recovery.

```sh
cd ~
# Requires: sudo
if sudo test -e /etc/gaia/passphrase; then
  echo "/etc/gaia/passphrase already exists; leaving it as it is"
else
  head -c 32 /dev/urandom | base64 -w0 | sudo install -o gaia -g gaia -m 0600 /dev/stdin /etc/gaia/passphrase
fi
sudo stat -c '%a %U' /etc/gaia/passphrase
```

```text
600 gaia
```

## 6. Create the certificates and initialize Gaia

Gaia authenticates every caller by a certificate. `gaia certs generate` creates the certificate authority, the server certificate and the admin certificate for the command line in `/etc/gaia/certs`. The server certificate names `localhost`; when clients connect from other hosts, add `--server-name <dns name>` to the command. `gaia init` then creates the encrypted database in `/var/lib/gaia/gaia.db`.

Both commands run as `gaia`, so the files belong to the service account. No configuration file is needed: Gaia's defaults are `/etc/gaia/certs`, `/var/lib/gaia/gaia.db` and `127.0.0.1:50051`. A rerun skips the block when the database already exists.

```sh
cd ~
# Requires: gaia, sudo
if sudo test -e /var/lib/gaia/gaia.db; then
  echo "/var/lib/gaia/gaia.db already exists; leaving it as it is"
else
  sudo -u gaia gaia certs generate -o /etc/gaia/certs
  sudo -u gaia gaia init --passphrase-file /etc/gaia/passphrase --auto-certs
fi
```

## 7. Write the unit

The unit is Gaia's hardened service unit, committed in the repository as `deploy/systemd/gaia.service`. Four lines make it unattended:

- `ExecStart=/usr/local/bin/gaia start --config /etc/gaia/gaia-config.yaml` starts the daemon; a missing configuration file is fine, because Gaia applies its defaults.
- `Environment=GAIA_PASSPHRASE_FILE=/etc/gaia/passphrase` names the file the daemon reads its passphrase from at every start. It is a path, not a secret.
- `RestartPreventExitStatus=3` stops systemd from restarting the daemon when it exits with status 3, which means the unlock failed. Restarting cannot fix a wrong or unreadable passphrase file, so the unit stops and `journalctl -u gaia` says why.
- `TimeoutStopSec=10s` is the ceiling for a stop. The daemon forces an exit 5 seconds after a stop signal, so a stop returns well inside it.

```sh
cd ~
# Requires: sudo
sudo tee /etc/systemd/system/gaia.service > /dev/null <<'EOF'
# Gaia Secrets Management Daemon - standalone systemd unit
#
# This unit mirrors deploy/ansible/roles/gaia/templates/gaia.service.j2. The two
# files carry the same four lifecycle settings: the `start` command,
# GAIA_PASSPHRASE_FILE, RestartPreventExitStatus=3 and TimeoutStopSec=10s.
#
# A missing /etc/gaia/gaia-config.yaml is fine: the daemon applies its defaults.
# The passphrase file must be mode 0600 and owned by the service user (gaia).
# Stop completes within about 5 s (the daemon's forced exit), under the 10 s
# ceiling set by TimeoutStopSec.

[Unit]
Description="Gaia Secrets Management Daemon"
Documentation=https://github.com/stain-win/gaia
After=network.target network-online.target
Wants=network-online.target

[Service]
# It is a security best practice to run daemons as a non-root user.
# You will need to create this user and group first.
User=gaia
Group=gaia

Type=simple
ExecStart=/usr/local/bin/gaia start --config /etc/gaia/gaia-config.yaml

# Unattended unlock: the daemon reads the master passphrase from this file at
# start. The value is a path, not a secret. Never put the passphrase itself in
# this unit.
Environment=GAIA_PASSPHRASE_FILE=/etc/gaia/passphrase

# Automatically restart the service on failure
Restart=on-failure
RestartSec=5s
# Exit status 3 is an unlock failure (wrong passphrase or unreadable file).
# Restarting cannot fix it, so do not crash-loop. See `journalctl -u gaia`.
RestartPreventExitStatus=3
# Longer than the daemon's 5 s forced exit after a stop signal.
TimeoutStopSec=10s

# The working directory for the daemon, where it can store its database file.
WorkingDirectory=/var/lib/gaia

# Configure logging to use the systemd journal.
StandardOutput=journal
StandardError=journal
SyslogIdentifier=gaia

# Increase the file descriptor limit, which is good practice for services
# that might handle many connections or files.
LimitNOFILE=65536

# =============================================================================
# SECURITY HARDENING
# (Kept in sync with deploy/ansible/roles/gaia/templates/gaia.service.j2)
# =============================================================================

# Private /tmp directory
PrivateTmp=true

# Protect system directories
ProtectSystem=strict

# Protect home directories
ProtectHome=true

# Read-write paths (database, config, logs)
ReadWritePaths=/var/lib/gaia /etc/gaia /var/log/gaia

# Prevent privilege escalation
NoNewPrivileges=true

# Restrict kernel capabilities
CapabilityBoundingSet=
AmbientCapabilities=

# Protect kernel tunables
ProtectKernelTunables=true
ProtectKernelModules=true
ProtectKernelLogs=true

# Protect control groups
ProtectControlGroups=true

# Restrict address families to IPv4/IPv6 only
RestrictAddressFamilies=AF_INET AF_INET6

# Restrict namespaces
RestrictNamespaces=true

# Restrict realtime scheduling
RestrictRealtime=true

# Disable personality changes
LockPersonality=true

# System call filter
SystemCallFilter=@system-service
SystemCallErrorNumber=EPERM

# Memory deny write-execute
MemoryDenyWriteExecute=true

[Install]
WantedBy=multi-user.target
EOF
```

## 8. Enable and start the service

`systemctl enable --now` starts the daemon and makes it start at boot. The unit has `Type=simple`, so systemd marks it active before the unlock has finished, and `systemctl is-active` alone proves nothing. The block therefore polls `gaia status` for up to 30 seconds. The line under the block is the proof that the daemon is running and unlocked.

```sh
cd ~
# Requires: gaia, sudo
sudo systemctl daemon-reload
sudo systemctl enable --now gaia
for i in $(seq 1 30); do
  if sudo -u gaia gaia status 2> /dev/null | grep -q unlocked; then break; fi
  sleep 1
done
sudo -u gaia gaia status
```

```text
Gaia daemon status: unlocked
```

## 9. Register a client with a policy

A client is an identity for one application. Registering it issues a certificate whose common name is the client name, and registration alone lets a client read all of its own secrets and the common ones, so the policy file narrows what this client may do: read and list the secrets under `my-app/production`. The first block writes the policy and registers the client as `gaia`, with its certificate bundle going to `/var/lib/gaia/bundles/my-app`.

```sh
cd ~
# Requires: gaia, sudo
sudo tee /etc/gaia/my-app-policy.json > /dev/null <<'EOF'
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
sudo -u gaia gaia clients register my-app -o /var/lib/gaia/bundles/my-app --policy /etc/gaia/my-app-policy.json --json
```

The bundle (`ca.crt`, `my-app.crt` and `my-app.key`) is closed to every account except `gaia`. The next block hands a copy to the account that runs your application, here your own account, keeping the modes: the directory `0700`, the certificates `0644` and the key `0600`. Loosening them is never needed.

```sh
cd ~
# Requires: sudo, /var/lib/gaia/bundles/my-app/my-app.key
sudo cp -rp /var/lib/gaia/bundles/my-app ~/my-app-creds
sudo chown -R "$(id -u):$(id -g)" ~/my-app-creds
```

## 10. Import a secret

Import needs the client to exist, so it comes after registration. The file is written by `gaia` with mode `0600`, imported, and removed right after. Real secrets never stay on disk in plaintext; keep them in Gaia.

```sh
cd ~
# Requires: gaia, sudo
umask 077
sudo -u gaia tee /var/lib/gaia/seed.json > /dev/null <<'EOF'
{"my-app":{"production":{"database_url":"postgres://systemd:example@db:5432/app"}}}
EOF
sudo -u gaia gaia secrets import /var/lib/gaia/seed.json
sudo -u gaia rm /var/lib/gaia/seed.json
```

## 11. Stop and restart

`systemctl stop gaia` returns within about 5 seconds, because the daemon forces an exit after that long, and `TimeoutStopSec=10s` is the ceiling. A restart unlocks again from the same passphrase file with no human involved, which is the property that lets a host reboot or an update leave Gaia running.

If the passphrase file is wrong or unreadable, the daemon exits with status 3 and systemd leaves it stopped instead of restarting it in a loop. `journalctl -u gaia` shows the reason, and `sudo -u gaia gaia status` reports that the daemon is not running.

This block restarts the service and polls until the daemon is unlocked again. The line under the block is the proof.

```sh
cd ~
# Requires: gaia, sudo
sudo systemctl restart gaia
for i in $(seq 1 30); do
  if sudo -u gaia gaia status 2> /dev/null | grep -q unlocked; then break; fi
  sleep 1
done
sudo -u gaia gaia status
```

```text
Gaia daemon status: unlocked
```

## 12. Fetch the secret as the client

`gaia exec` connects as the client named in its configuration, reads the client's secrets and injects each one into the environment of a command. The configuration points it at the client's certificate bundle instead of the admin certificates.

Secret names become environment variables as `GAIA_<NAMESPACE>_<ID>`, upper-cased, so `production/database_url` is `GAIA_PRODUCTION_DATABASE_URL`. The command prints the length of the value, not the value, and the output shown under the block is its last line. It proves that the client authenticated with its own certificate over mTLS and received its secret from a daemon that restarted unlocked.

```sh
cd ~
# Requires: gaia, my-app-creds/my-app.key
cat > client-config.yaml <<'EOF'
daemon:
  listen_addr: 127.0.0.1:50051
tls:
  certs_directory: ./my-app-creds
gaia_client_cert_file: my-app.crt
gaia_client_key_file: my-app.key
EOF
gaia -c client-config.yaml exec -- sh -c 'echo "database_url has ${#GAIA_PRODUCTION_DATABASE_URL} characters"'
```

```text
database_url has 38 characters
```

To stop the service, run `sudo systemctl stop gaia`. The database, the certificates and the passphrase file stay where they are.

## Unlock by hand at boot

The unit unlocks the daemon from the passphrase file, so a reboot needs nobody. The file is as sensitive as the passphrase itself. If you would rather not keep it on the host, first store its content somewhere safe, because the database cannot be opened without it. Then delete the `Environment=GAIA_PASSPHRASE_FILE=/etc/gaia/passphrase` line from the unit, run `sudo systemctl daemon-reload` and `sudo systemctl restart gaia`, and delete the file. From then on the daemon starts locked, and serves no secret until someone unlocks it:

```bash
sudo -u gaia gaia unlock
```

## Monitor the service

```bash
systemctl status gaia
sudo journalctl -u gaia -f
sudo -u gaia gaia status
sudo -u gaia gaia doctor
```

`gaia status` prints `unlocked` or `locked` and exits with status 0 in both cases, so a health check has to read the text. [`gaia doctor`](/reference/cli/doctor) runs the health checks. On a new deployment it reports `policy.access` as failed for `gaia_client`, the administrator, which has no policy until you set one, and exits with status 1.

Audit logging is off by default. See [Audit logging](/operations/audit-logging) to turn it on.

## Back up

Stop the service, so that the database is not being written, and copy the database and the certificates:

```bash
sudo systemctl stop gaia
sudo sh -c 'umask 077 && tar -C / -czf /root/gaia-backup.tar.gz var/lib/gaia/gaia.db etc/gaia/certs'
sudo systemctl start gaia
```

The archive holds every private key, the certificate authority key included. Protect it as you protect the originals, and move it to another host. The passphrase is not in it. Keep the passphrase somewhere safe and apart from the archive, because a restored database cannot be opened without it.

## Upgrade

Install the new release as [Update](/operations/install#update) describes, then run `sudo systemctl restart gaia`. A running daemon keeps the old binary until it is restarted.

## Next steps

- [Concepts](/concepts): clients, namespaces, policies and how access is decided.
- [Ansible](/deployment/ansible): the same deployment, applied to one or many hosts from a playbook.
