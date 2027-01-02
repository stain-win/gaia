---
title: "Deploy with Ansible"
description: "Install, initialize and unlock Gaia on a Linux host with one Ansible play: a service user, a passphrase file from a protected variables file, certificates, a hardened unit, and a client that reads a secret after a restart."
---

# Deploy with Ansible

One Ansible play installs, initializes and unlocks Gaia on a Linux host. It ends with a daemon that is running and unlocked, comes back unlocked after a restart with nobody typing a passphrase, and serves a secret to a registered client over mTLS.

Choose this guide over [systemd](/deployment/systemd) when you manage several hosts, or when the hosts are already managed with Ansible: the same play applies the same deployment to every host in the inventory, and running it again is safe. The role is the same deployment the systemd guide builds by hand, so read that guide when you want to see each step as a plain command.

The commands run the play against the machine you are on (`ansible_connection=local`), so the guide is self-contained. To deploy to other hosts, replace the inventory in step 4 with one that names them; everything else stays the same. The commands target a Debian or Ubuntu host and assume your account can run `sudo`.

Before step 1, on Debian and Ubuntu, install the one package a stock machine lacks: step 1 builds a virtual environment, and `python3 -m venv` needs the `python3-venv` package, so run `sudo apt-get install -y python3-venv`. Every target host also needs `curl`, `ca-certificates` and `tar`: step 2 fetches the role with `curl` and `tar`, and the role verifies its HTTPS download with `ca-certificates` and unpacks the archive with `tar` on the target host. Here the machine you run the guide on is its own target host.

The passphrase and the audit key never appear in a command line. They live in one variables file that only you can read, and the role writes the passphrase to a file that only the `gaia` account can read.

Each block below starts with `cd` and a `# Requires:` line, so it runs the same whether you paste it into a terminal or a script runs it on its own. Blocks share no shell state: a variable set in one block is not set in the next.

## 1. Install Ansible

The block creates a virtual environment in `~/ansible-venv` and installs `ansible-core` into it, pinned to an exact version, so nothing is installed system wide and the run does not depend on whatever Ansible the machine already has. The last line prints the installed version, and the line under the block is what it shows. The default play uses only modules that ship with `ansible-core`, so it needs no Ansible collections. The optional firewall and Docker access settings of the role need the collections listed in `requirements.yml` in the role directory; this guide does not use them.

```sh
cd ~
# Requires: python3
python3 -m venv ~/ansible-venv
~/ansible-venv/bin/pip install --disable-pip-version-check --quiet ansible-core==2.19.15
~/ansible-venv/bin/ansible-playbook --version
```

```text
ansible-playbook [core 2.19.15]
```

## 2. Get the role

The role lives in the `deploy/ansible` directory of the Gaia repository. The block downloads the source archive of the release you are installing from GitHub over HTTPS, by the tag that names that release, and extracts only that directory into `~/gaia-ansible`. The role downloads the Gaia binary itself, checks it against the release `checksums.txt` and installs it, so there is nothing else to fetch.

```sh
cd ~
# Requires: curl, tar
# step: download ansible=./gaia-ansible gaia=/usr/local/bin/gaia
VERSION=0.0.2
curl -fsSLo gaia-source.tar.gz "https://github.com/stain-win/gaia/archive/refs/tags/v${VERSION}.tar.gz"
mkdir -p gaia-ansible
tar -xzf gaia-source.tar.gz --strip-components=3 -C gaia-ansible "gaia-${VERSION}/deploy/ansible"
rm gaia-source.tar.gz
```

## 3. Write the variables file

The play needs two secrets: the passphrase that unlocks the database and the key that signs the audit log. The block writes both to `~/.gaia/ansible-vars.yml`, each 32 random bytes, base64-encoded, under `umask 077` so the file and its directory are closed to every other account. The values are built inside the block and never echoed. The block does nothing when the file already exists, so running this page twice cannot replace the passphrase of a database you already created. The line under the block is the file mode.

```sh
cd ~
# Requires: none
if [ -e ~/.gaia/ansible-vars.yml ]; then
  echo "~/.gaia/ansible-vars.yml already exists; leaving it as it is"
else
  umask 077
  mkdir -p ~/.gaia
  {
    printf 'gaia_passphrase: "%s"\n' "$(head -c 32 /dev/urandom | base64 -w0)"
    printf 'gaia_audit_hmac_key: "%s"\n' "$(head -c 32 /dev/urandom | base64 -w0)"
  } > ~/.gaia/ansible-vars.yml
fi
stat -c '%a' ~/.gaia/ansible-vars.yml
```

```text
600
```

Back this file up somewhere that is not this host, for example in your password manager. The passphrase in it is the only way to open the database: if you lose it, you lose the data.

Never write either value on the `ansible-playbook` command line, where it lands in the shell history and the process list. On a host that other people can reach, encrypt the file with Ansible Vault and pass the vault password when you run the play. The commands below need a vault password you type, so this guide does not run them.

```text
~/ansible-venv/bin/ansible-vault encrypt ~/.gaia/ansible-vars.yml
~/ansible-venv/bin/ansible-playbook -i inventory.ini site.yml -e gaia_version=0.0.2 -e "@$HOME/.gaia/ansible-vars.yml" --ask-vault-pass
```

## 4. Run the play

The play runs its tasks as root through `sudo` (Ansible's become), using the account that runs `ansible-playbook`. If your `sudo` asks for a password, add `--ask-become-pass` (short form `-K`) to the `ansible-playbook` command below and type the password when it prompts; the command shown assumes passwordless `sudo`.

The inventory names one host, this machine, in the group `gaia_servers` that the playbook targets. For other hosts, list them under that group with their `ansible_host` and `ansible_user`.

`gaia_version` is the release to install, written without a leading `v`. The play refuses to run without it, because a `latest` lookup would not find a pre-release. `gaia_listen_addr` keeps the daemon on the loopback address, which is all a single host needs; the role's default is `0.0.0.0:50051`, for hosts that serve clients on other machines, and then you also set `gaia_server_name` to the DNS name those clients use.

The play ends with one line per host. `failed=0` means every task passed.

```sh
cd ~/gaia-ansible
# Requires: ./site.yml, ~/ansible-venv/bin/ansible-playbook, ~/.gaia/ansible-vars.yml, sudo
cat > inventory.ini <<'EOF'
[gaia_servers]
localhost ansible_connection=local
EOF
~/ansible-venv/bin/ansible-playbook -i inventory.ini site.yml \
  -e gaia_version=0.0.2 \
  -e gaia_listen_addr=127.0.0.1:50051 \
  -e "@$HOME/.gaia/ansible-vars.yml"
```

```text
failed=0
```

## 5. What the role did

The play ran the `gaia` role from `~/gaia-ansible/roles/gaia`. In order, it:

- installed the `acl` package, which Ansible needs to run tasks as the `gaia` account, and `cron`, for the daily backup job the role sets up by default (turn it off with `gaia_backup_enabled: false`);
- created the `gaia` system user and group and the directories `/etc/gaia`, `/var/lib/gaia` and `/var/log/gaia`, all closed to every other account (mode `0750`). `/var/lib/gaia` and `/var/log/gaia` belong to `gaia`; `/etc/gaia` belongs to `root` with group `gaia`, so the service reads its configuration and passphrase file from it but cannot create or replace anything there, and only `/etc/gaia/certs` inside it belongs to `gaia`;
- installed the binary at `/usr/local/bin/gaia`, verified against the release checksums, and left an existing binary of the same version alone;
- wrote `/etc/gaia/gaia-config.yaml` (mode `0600`, because it holds the audit key);
- generated the certificate authority, the server certificate and the admin certificate in `/etc/gaia/certs`, with every private key readable by `gaia` only (mode `0600`);
- wrote the passphrase to `/etc/gaia/passphrase`, owned by `gaia`, mode `0600`, from the variable, with `no_log` set on those tasks so the value is not printed even when a task fails. It writes the file only while the database does not exist yet, or when the file is missing or empty: a non-empty file of an existing database is kept as it is;
- ran `gaia init` once, and only because the database did not exist yet;
- installed the unit with `GAIA_PASSPHRASE_FILE=/etc/gaia/passphrase`, which is a path and not a secret, `RestartPreventExitStatus=3`, so a wrong passphrase file stops the service instead of looping, and `TimeoutStopSec=10s`;
- started the service and polled `gaia status` until it reported `unlocked`.

The unit starts with `Type=simple`, so systemd calls it active before the unlock has finished. That is why the last task of the play waits for `unlocked` and does not trust the service state. The line under the block is the same proof, from the service account.

```sh
cd ~
# Requires: gaia, sudo
sudo -u gaia gaia status --config /etc/gaia/gaia-config.yaml
```

```text
Gaia daemon status: unlocked
```

## 6. Run it again

The play is safe to run again. An unchanged second run reports no change for the configuration, the unit file or the backup script, because their templates carry nothing that differs between runs, and so it does not restart the daemon. It skips the download because the installed binary already has the version you asked for, and skips `gaia init` because the database exists. As in step 4, add `--ask-become-pass` to the command below if your `sudo` asks for a password.

The passphrase file is protected by the role. It never replaces a non-empty passphrase file once the database exists: on a later run it keeps the file and restores its owner and mode. An empty one is rewritten from `gaia_passphrase`, because an empty file cannot unlock anything, and a missing one with no `gaia_passphrase` stops the play with a message that names the file. The play also stops when the path is a symlink or not a regular file, and does not follow or change it. It stops at the passphrase step, after the install, configuration and certificate steps have already run, so a re-run starts from that state. When `gaia_passphrase` in your variables differs from the file, the play prints a warning and does not change the file or restart the service for it, because the file is what unlocks the existing database. To change the passphrase of an existing database, run `gaia rotate-password` on the host, then write the new value to `/etc/gaia/passphrase` and to your variables file.

Re-running is how you apply any other changed variable to every host. The second run must also end with `failed=0`, and the daemon must still be unlocked.

```sh
cd ~/gaia-ansible
# Requires: ./inventory.ini, ~/ansible-venv/bin/ansible-playbook, ~/.gaia/ansible-vars.yml, sudo
~/ansible-venv/bin/ansible-playbook -i inventory.ini site.yml \
  -e gaia_version=0.0.2 \
  -e gaia_listen_addr=127.0.0.1:50051 \
  -e "@$HOME/.gaia/ansible-vars.yml"
sudo -u gaia gaia status --config /etc/gaia/gaia-config.yaml
```

```text
failed=0
Gaia daemon status: unlocked
```

## 7. Restart the service

A restart unlocks again from the same passphrase file with no human involved, which is the property that lets a host reboot or an update leave Gaia running. If the passphrase file is wrong or unreadable, the daemon exits with status 3 and systemd leaves it stopped; `journalctl -u gaia` shows the reason.

The block restarts the service and polls until the daemon is unlocked again. The line under the block is the proof.

```sh
cd ~
# Requires: gaia, sudo
sudo systemctl restart gaia
for i in $(seq 1 30); do
  if sudo -u gaia gaia status --config /etc/gaia/gaia-config.yaml 2> /dev/null | grep -q unlocked; then break; fi
  sleep 1
done
sudo -u gaia gaia status --config /etc/gaia/gaia-config.yaml
```

```text
Gaia daemon status: unlocked
```

## 8. Register a client with a policy

A client is an identity for one application. Registering it issues a certificate whose common name is the client name, and registration alone lets a client read all of its own secrets and the common ones, so the policy file narrows what this client may do: read and list the secrets under `my-app/production`. The block writes the policy and registers the client as `gaia`, with its certificate bundle going to `/var/lib/gaia/bundles/my-app`.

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
sudo -u gaia gaia clients register my-app -o /var/lib/gaia/bundles/my-app --policy /etc/gaia/my-app-policy.json --json --config /etc/gaia/gaia-config.yaml
```

The bundle (`ca.crt`, `my-app.crt` and `my-app.key`) is closed to every account except `gaia`. The next block hands a copy to the account that runs your application, here your own account, keeping the modes: the directory `0700`, the certificates `0644` and the key `0600`. Loosening them is never needed.

```sh
cd ~
# Requires: sudo, /var/lib/gaia/bundles/my-app/my-app.key
sudo cp -rp /var/lib/gaia/bundles/my-app ~/my-app-creds
sudo chown -R "$(id -u):$(id -g)" ~/my-app-creds
```

## 9. Import a secret

Import needs the client to exist, so it comes after registration. The file is written by `gaia` with mode `0600`, imported, and removed right after. Real secrets never stay on disk in plaintext; keep them in Gaia.

```sh
cd ~
# Requires: gaia, sudo
umask 077
sudo -u gaia tee /var/lib/gaia/seed.json > /dev/null <<'EOF'
{"my-app":{"production":{"database_url":"postgres://ansible:example@db:5432/app"}}}
EOF
sudo -u gaia gaia secrets import /var/lib/gaia/seed.json --config /etc/gaia/gaia-config.yaml
sudo -u gaia rm /var/lib/gaia/seed.json
```

## 10. Fetch the secret as the client

`gaia exec` connects as the client named in its configuration, reads the client's secrets and injects each one into the environment of a command. The configuration points it at the client's certificate bundle instead of the admin certificates.

Secret names become environment variables as `GAIA_<NAMESPACE>_<ID>`, upper-cased, so `production/database_url` is `GAIA_PRODUCTION_DATABASE_URL`. The command prints the length of the value, not the value, and the output shown under the block is its last line. It proves that the client authenticated with its own certificate over mTLS and received its secret from a daemon that the play installed and that restarted unlocked.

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

## Files and permissions

The role sets these owners and modes. The daemon creates the database itself.

| Path | Owner and group | Mode | What it is |
| --- | --- | --- | --- |
| `/etc/gaia` | `root:gaia` | `0750` | Configuration directory |
| `/etc/gaia/certs` | `gaia:gaia` | `0750` | Certificate directory |
| `/etc/gaia/certs/ca.key` | `gaia:gaia` | `0600` | Key of the certificate authority |
| `/etc/gaia/certs/server.key` | `gaia:gaia` | `0600` | Key of the daemon |
| `/etc/gaia/certs/gaia_client.key` | `gaia:gaia` | `0600` | Key of the administrator |
| `/etc/gaia/certs/ca.crt` | `gaia:gaia` | `0644` | Certificate, public |
| `/etc/gaia/certs/server.crt` | `gaia:gaia` | `0644` | Certificate, public |
| `/etc/gaia/certs/gaia_client.crt` | `gaia:gaia` | `0644` | Certificate, public |
| `/etc/gaia/gaia-config.yaml` | `gaia:gaia` | `0600` | Configuration, holds the audit key |
| `/etc/gaia/passphrase` | `gaia:gaia` | `0600` | Passphrase file the unit reads |
| `/var/lib/gaia` | `gaia:gaia` | `0750` | Data directory |
| `/var/lib/gaia/gaia.db` | `gaia:gaia` | `0600` | Encrypted database |

The administrator key is readable by `gaia` alone, so run administrative commands as that account: `sudo -u gaia gaia status --config /etc/gaia/gaia-config.yaml`.

## The variables of the role

Every variable and its default is in the role: `~/gaia-ansible/roles/gaia/defaults/main.yml` in your copy, or [the same file of that release](https://github.com/stain-win/gaia/blob/v0.0.2/deploy/ansible/roles/gaia/defaults/main.yml). Set the ones you want to change in your variables file, or with `-e`.

One default matters for the network: `gaia_listen_addr` is `0.0.0.0:50051`, so the daemon listens on every interface unless you set it. The commands on this page set it to the loopback address.

## Open the port in the firewall

The role leaves the firewall alone by default. With `gaia_configure_firewall: true` it opens the port of `gaia_listen_addr` with `ufw` or `firewalld`, whichever the host has. List the addresses that may connect in `gaia_firewall_allowed_ips`. **While that list is empty, the role opens the port to every address.** The firewall tasks need the collections in `requirements.yml` of the role archive.

## Give containers on the host access to certificates

With `gaia_docker_acl_enabled: true` the role grants the group `gaia_docker_group` (by default `docker`) read access to `/etc/gaia/certs` with a POSIX ACL, and sets a default ACL so that files created there later are covered. It needs the `ansible.posix` collection. To apply only this part, run the play with `--tags docker`. To check the result, run `sudo getfacl /etc/gaia/certs` on the host.

- The key of the certificate authority, the server key and the administrator key are left out and stay `0600`.
- Every member of the group can read every other key in that directory. Such a key has mode `0640`, and a check that wants an owner-only key, such as `cert.permissions` of [`gaia doctor`](/reference/cli/doctor), fails on it.
- The access covers that directory only. The bundles that [step 8](#8-register-a-client-with-a-policy) writes to `/var/lib/gaia/bundles` are not covered.

## Backups

The role installs a backup job by default. `/usr/local/bin/gaia-backup.sh` runs from the crontab of `gaia` every day at 02:00, writes to `/backup/gaia` (mode `0750`), removes copies older than 30 days, and logs to `/var/log/gaia/backup.log`. Each run copies:

- the database,
- the certificate directory, **with every private key in it**, the certificate authority key included,
- the configuration file, which holds the audit key.

Protect these copies as you protect the originals, and move them to another host: a backup on the same disk is lost with the disk. The job does not copy the passphrase file. Keep the passphrase somewhere safe, because a restored database cannot be opened without it.

The job copies the database while the daemon runs. For a copy that is certain to be consistent, stop the service, copy `/var/lib/gaia/gaia.db`, and start the service again.

## Run part of the role

`--tags` limits the play to some parts: `install`, `configure`, `certificates`, `service`, `docker`, `firewall` and `backup`. The checks before the installation always run, so pass your variables file as in [step 4](#4-run-the-play).

## Upgrade Gaia

Run the install and service tags with the new version:

```bash
cd ~/gaia-ansible
~/ansible-venv/bin/ansible-playbook -i inventory.ini site.yml \
  --tags install,service \
  -e gaia_listen_addr=127.0.0.1:50051 \
  -e "@$HOME/.gaia/ansible-vars.yml" \
  -e gaia_version=<new-version> \
  --ask-become-pass
```

The play downloads the release and checks it against its checksums, keeps a copy of the old binary next to it, stops the service, replaces the binary and checks that it runs. If that fails, it puts the old binary back. It then starts the service, which unlocks from the passphrase file, and waits until the daemon reports `unlocked`. Add `--ask-vault-pass` if your variables file is encrypted.

## Troubleshooting

For a message of the daemon or of the command line, search [Errors](/troubleshooting/errors). The entries here are about the play and the service it installs.

### The service stopped and does not restart

The daemon exits with status 3 when it cannot unlock: the passphrase in the file is wrong, or the file cannot be read. The unit does not restart it, because a restart cannot fix either cause. Read the reason, then correct the file, or its owner (`gaia`) and mode (`0600`), and start the service:

```bash
sudo journalctl -u gaia -n 50
sudo ls -l /etc/gaia/passphrase
sudo systemctl start gaia
```

The play does not replace the contents of a non-empty passphrase file once the database exists, so running it again does not repair a wrong passphrase. It does rewrite a missing or empty file from `gaia_passphrase`.

### Commands fail with a permission or connection error

Run them as the service account, and name the configuration file:

```bash
sudo -u gaia gaia status --config /etc/gaia/gaia-config.yaml
sudo -u gaia gaia doctor --config /etc/gaia/gaia-config.yaml
```

On a new deployment `doctor` reports `policy.access` as failed for `gaia_client`, the administrator, which has no policy until you set one.

### The play stops at the audit key

The play refuses a `gaia_audit_hmac_key` that is shorter than 32 characters, uses fewer than 8 distinct characters, is a placeholder of the role or its inventories, or contains `change`, `placeholder`, `example` or `test-key`. Set a random value, for example from `openssl rand -hex 32`.

### The play stops and asks for `gaia_passphrase`

Either the database does not exist yet, so the first run needs the passphrase, or the passphrase file is missing or empty. The play stops at this point after the install, configuration and certificate steps have already run, so the next run starts from that state. Pass your variables file again, or restore the passphrase file from your backup.

## Next steps

- [systemd](/deployment/systemd): what the unit and each file do, built by hand with plain commands.
- [Concepts](/concepts): clients, namespaces, policies and how access is decided.
