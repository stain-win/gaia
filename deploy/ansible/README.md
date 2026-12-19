# Gaia Ansible Deployment

Ansible playbook that deploys the Gaia secrets daemon on a Linux server from a
pre-built release binary. A run ends with the daemon **installed, initialised
and unlocked**: you do not unlock it by hand.

Step-by-step guide: `/deployment/ansible` on the Gaia docs site.

## What the role does

1. Checks that `gaia_version` is set (there is no `latest` lookup) and, while
   audit logging is on, that the audit HMAC key is usable: the play refuses any
   key shorter than 32 characters, any key built from fewer than 8 distinct
   characters, the role default, the placeholders in the shipped inventories,
   and any key containing "change", "placeholder", "example" or "test-key" in
   any letter case.
2. Creates the `gaia` system user and group and the directories under
   `/etc/gaia`, `/var/lib/gaia` and `/var/log/gaia`.
3. Downloads the release archive, verifies it against the release
   `checksums.txt` (SHA-256) and installs the binary. An upgrade backs up the
   previous binary to `<binary>.bak` and restores it if the new one fails a
   post-install check.
4. Writes the config file (`/etc/gaia/gaia-config.yaml`).
5. Generates the mTLS certificates (CA, server, admin client).
6. Writes the master passphrase to `/etc/gaia/passphrase` (mode `0600`, owned by
   `gaia`) before the database exists, and runs `gaia init` once. Once the
   database exists, a later run does not replace the file's contents, because
   the file is what unlocks the database. It does enforce owner `gaia` and mode
   `0600` on every run. It recreates a missing file, and rewrites an empty one
   (which cannot unlock anything), from `gaia_passphrase`; if the file is
   missing or empty and `gaia_passphrase` is not supplied, the play stops at
   this step and names the file; steps 1 to 5 have already run by then. When `gaia_passphrase` differs from a non-empty file
   (other than by a trailing newline, which the daemon ignores), the play prints
   a warning (no value in it) and leaves the file and the service alone. It
   refuses to run when the path is a symlink or not a regular file. To change
   the passphrase, use `gaia rotate-password` on the host, then write the new
   value to the file and to your vars file.
7. Installs the systemd unit, starts it, and polls `gaia status` until the
   daemon reports `unlocked`. The unit unlocks the daemon from the passphrase
   file on every start.
8. Optionally configures the firewall, Docker ACLs, backups and log rotation.

## Requirements

### Control node (your machine)

- A current ansible-core (2.14 or newer)
- SSH access to the target servers

### Target servers

- Ubuntu, Debian, RHEL/CentOS 8+ or Amazon Linux 2
- Python 3 (for Ansible modules)
- `sudo` access
- The `acl` package, which Ansible needs to run tasks as the `gaia` service
  user. The role installs it on Debian and RHEL-family hosts, so the target
  needs a working package manager and network access to its repositories. With
  the default `gaia_backup_enabled: true` the role also installs `cron`
  (`cronie` on RHEL-family hosts), which provides `crontab`.
- systemd

## Quick start

### 1. Configure the inventory

Edit `inventories/production/hosts.yml`:

```yaml
all:
  hosts:
    gaia-server:
      ansible_host: your-server-ip
      ansible_user: your-ssh-user
      ansible_become: true
```

### 2. Set the variables

Required:

| Variable | Description |
|----------|-------------|
| `gaia_version` | Release to install, WITHOUT a leading `v` (for example `0.0.1-rc.17`). The inventories set it. |
| `gaia_passphrase` | The master passphrase. Supply it from Ansible Vault. Needed on the first run, when the database does not exist yet, and again whenever the passphrase file is missing or empty. Never commit the value. |
| `gaia_audit_hmac_key` | Audit-log HMAC key. While audit logging is on, the play refuses any key shorter than 32 characters, any key built from fewer than 8 distinct characters, the role default, the inventory placeholders, and any key containing "change", "placeholder", "example" or "test-key" (any letter case). Generate one with `openssl rand -hex 32`. |

Optional:

| Variable | Description |
|----------|-------------|
| `gaia_server_name` | DNS name clients on other hosts use to reach Gaia. It is added to the server certificate (`localhost` is always included). Leave it empty when every client runs on the same host. |

Keep the passphrase in an Ansible Vault file and reference it from the
inventory:

```bash
ansible-vault create inventories/production/group_vars/all/vault.yml
# the file defines:  vault_gaia_passphrase: "<your master passphrase>"
```

```yaml
# inventories/production/group_vars/all.yml
gaia_passphrase: "{{ vault_gaia_passphrase }}"
```

Use a strong passphrase (25 or more characters). Do not write the value in an
inventory, a unit file or a command line.

> The audit HMAC key sits in `/etc/gaia/gaia-config.yaml`, which is mode `0600`.
> Generate a random value and store it in Vault too.

### 3. Run the playbook

```bash
# Full installation (asks for the vault password)
ansible-playbook -i inventories/production/hosts.yml site.yml --ask-vault-pass

# Another version
ansible-playbook -i inventories/production/hosts.yml site.yml \
  --extra-vars "gaia_version=0.0.1-rc.17"

# Dry run
ansible-playbook -i inventories/production/hosts.yml site.yml --check
```

### 4. Use the daemon

The play ends with an unlocked daemon. Run admin commands on the host as the
service user:

```bash
sudo -u gaia gaia status --config /etc/gaia/gaia-config.yaml
sudo -u gaia gaia doctor --config /etc/gaia/gaia-config.yaml

# Register a client; writes its certificates to DIR
sudo -u gaia gaia clients register CLIENT -o DIR --policy POLICY_FILE --json \
  --config /etc/gaia/gaia-config.yaml
```

## Permission model

Gaia authenticates with mTLS, and every key the role writes is owner-only.
There is no admin group: admin access is `sudo -u gaia`.

| File or directory | Mode | Purpose |
|-------------------|------|---------|
| `/etc/gaia/` | `0750` | Configuration directory, owned by `root`, group `gaia` (the service cannot create files here) |
| `certs/` | `0750` | Certificates directory, owned by `gaia` |
| `ca.key` | `0600` | CA private key (critical) |
| `server.key` | `0600` | Daemon private key |
| `gaia_client.key` | `0600` | Admin client key; `gaia doctor` rejects anything looser |
| `*.crt` | `0644` | Certificates (public) |
| `gaia-config.yaml` | `0600` | Config, holds the audit HMAC key |
| `passphrase` | `0600` | Master passphrase file, read by the unit |
| `gaia.db` | `0600` | Encrypted database |

## Service behaviour

The unit mirrors `deploy/systemd/gaia.service`; both carry the same lifecycle
settings:

- `ExecStart=... gaia start --config /etc/gaia/gaia-config.yaml`
- `Environment=GAIA_PASSPHRASE_FILE=/etc/gaia/passphrase` (a path, not a secret)
- `RestartPreventExitStatus=3`
- `TimeoutStopSec=10s`

**Stop.** The daemon exits within about 5 s of a stop signal; systemd waits up
to `TimeoutStopSec=10s` before it kills the process.

**Unlock failure.** A wrong passphrase or an unreadable passphrase file makes
the daemon exit with status 3. `RestartPreventExitStatus=3` stops systemd from
restarting it in a loop, because a restart cannot fix either cause. Read the
reason with `journalctl -u gaia`, then fix `/etc/gaia/passphrase` by hand (as
root) or its owner and mode, and run `sudo systemctl start gaia`. The play does
not replace that file's contents once the database exists, so running it again
does not repair a wrong passphrase file (it does recreate a missing or empty
one from `gaia_passphrase`).

## Directory structure

```
ansible/
├── README.md                      # This file
├── ansible.cfg                    # Ansible settings
├── site.yml                       # Main playbook
├── inventories/
│   ├── production/
│   │   ├── hosts.yml              # Production inventory
│   │   └── group_vars/
│   │       └── all.yml            # Production variables
│   └── staging/
│       ├── hosts.yml              # Staging inventory
│       └── group_vars/
│           └── all.yml            # Staging variables
└── roles/
    └── gaia/
        ├── defaults/main.yml      # Default variables
        ├── tasks/                 # install, configure, certificates, service, ...
        ├── handlers/main.yml      # Handlers
        └── templates/             # config, systemd unit, logrotate, backup
```

## Configuration variables

| Variable | Default | Description |
|----------|---------|-------------|
| `gaia_version` | *(none, required)* | Release to install, no leading `v` |
| `gaia_passphrase` | *(none, required on first run)* | Master passphrase, from Ansible Vault; written to the file before the database exists, and to recreate a missing or empty file; never replaces a non-empty file once the database exists |
| `gaia_passphrase_file` | `/etc/gaia/passphrase` | Where the role writes the passphrase file |
| `gaia_server_name` | `""` | Extra DNS name for the server certificate |
| `gaia_user` / `gaia_group` | `gaia` | Service user and group |
| `gaia_install_dir` | `/usr/local/bin` | Binary installation path |
| `gaia_config_dir` | `/etc/gaia` | Configuration directory |
| `gaia_data_dir` | `/var/lib/gaia` | Database directory |
| `gaia_log_dir` | `/var/log/gaia` | Log directory |
| `gaia_listen_addr` | `0.0.0.0:50051` | gRPC listen address |
| `gaia_log_level` | `info` | `debug`, `info`, `warn` or `error` |
| `gaia_cert_expiry_days` | `365` | Certificate validity in days |
| `gaia_timeout` | `10s` | Operation timeout |
| `gaia_service_started` | `true` | Start the service and wait for `unlocked` |
| `gaia_configure_firewall` | `false` | Configure firewall rules |
| `gaia_firewall_allowed_ips` | `[]` | IPs allowed to reach the Gaia port |
| `gaia_audit_enabled` | `true` | Enable audit logging |
| `gaia_audit_hmac_key` | *(placeholder, must be set)* | Audit HMAC key; the play refuses keys shorter than 32 characters, keys built from fewer than 8 distinct characters, and placeholders (see the required variables above) |
| `gaia_docker_acl_enabled` | `false` | Docker group read access to client certificates |
| `gaia_docker_group` | `docker` | Group for Docker access |

## Docker container access (ACLs)

Containers that read Gaia client certificates can be given access with a
default ACL on the certificates directory, with no change to Gaia's umask and no
service restart:

```yaml
# inventories/production/group_vars/all.yml
gaia_docker_acl_enabled: true
gaia_docker_group: "docker"
```

The role sets a default ACL for the `docker` group on `/etc/gaia/certs/`. The CA
key, the server key and the admin client key stay `0600` and the role removes
any docker-group ACL from them. Check the result with:

```bash
getfacl /etc/gaia/certs/
```

Re-apply it with `--tags docker`. This feature needs the `ansible.posix`
collection on the control node.

## Tags

```bash
ansible-playbook -i inventories/production/hosts.yml site.yml --tags install
ansible-playbook -i inventories/production/hosts.yml site.yml --tags configure
ansible-playbook -i inventories/production/hosts.yml site.yml --tags certificates
ansible-playbook -i inventories/production/hosts.yml site.yml --tags service
```

## Upgrading Gaia

Set the new `gaia_version` and run the install and service tags:

```bash
ansible-playbook -i inventories/production/hosts.yml site.yml \
  --tags install,service \
  --extra-vars "gaia_version=0.0.2"
```

The playbook downloads and verifies the new binary, stops the service,
replaces the binary and starts it again. The unit unlocks the daemon from the
passphrase file, so no manual unlock follows.

## Security hardening

- **Dedicated user:** the daemon runs as the unprivileged `gaia` user.
- **Owner-only keys:** see the permission table above.
- **systemd hardening:** PrivateTmp, ProtectSystem, NoNewPrivileges,
  MemoryDenyWriteExecute and more, in the unit.
- **No passphrase in the unit:** the unit carries only the path to the file.
- **Optional firewall:** limit access to specific IPs.

Also consider full disk encryption (LUKS), restricted SSH access, regular
backups and monitoring the audit log.

## Troubleshooting

### The service stopped and does not restart

An unlock failure exits with status 3 and is not restarted on purpose.

```bash
journalctl -u gaia -n 50
sudo systemctl status gaia
ls -l /etc/gaia/passphrase     # expect: -rw------- gaia gaia
```

Fix the passphrase file or its mode and owner (`0600`, owned by `gaia`) by
hand, then `sudo systemctl start gaia`; the play does not replace the file's
contents once the database exists (an empty file is the exception and is
rewritten from `gaia_passphrase`), but it does enforce owner `gaia` and mode
`0600` on every run. Check the daemon afterwards with
`sudo -u gaia gaia status --config /etc/gaia/gaia-config.yaml`.

### Commands fail with "permission denied" or "could not connect"

Run them as the service user, because the admin key is owner-only:

```bash
sudo -u gaia gaia status --config /etc/gaia/gaia-config.yaml
sudo -u gaia gaia doctor --config /etc/gaia/gaia-config.yaml
```

### The play stops at the audit HMAC key

`gaia_audit_hmac_key` is shorter than 32 characters, is built from fewer than 8
distinct characters, is a placeholder shipped with the role or the inventories,
or contains "change", "placeholder",
"example" or "test-key". Set a random value from Ansible Vault:

```bash
openssl rand -hex 32
```

### The play stops asking for `gaia_passphrase`

Either the database does not exist yet, so the first run needs the passphrase,
or the database exists and `/etc/gaia/passphrase` is missing or empty, so the
play needs `gaia_passphrase` to recreate it (the message names the file; the
play stops at the passphrase step, after the install, configuration and
certificate steps have already run, so a re-run starts from that state). Pass the Vault file with
`--ask-vault-pass` or `-e @/secure/path/gaia-secrets.yml`, or restore the file
from your backup.
