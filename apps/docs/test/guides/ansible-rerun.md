# Ansible re-run proof (test only)

This page is not published. It is the second half of a CI chain: `scripts/run-guide.mjs deployment-ansible-rerun` runs the whole Ansible guide (`content/deployment/ansible.md`) first, in one systemd container, and then this page in the same container, as the same user. It proves that running the guide's commands a second time, with a changed passphrase and a changed audit key, leaves the database openable (CR-02, verification gap 3).

The page records and compares sha256 digests only. It never prints a passphrase, an audit key, or a digest of either: the digests live in files under `~` and are compared inside a block.

## 1. Record what must not change

The digest of the passphrase file the role wrote, and the digest of the variables file step 3 of the guide wrote.

```sh
cd ~
# Requires: sudo, sha256sum, ~/.gaia/ansible-vars.yml
sudo sha256sum /etc/gaia/passphrase | cut -d' ' -f1 > ~/rerun-passphrase.sha256
sha256sum ~/.gaia/ansible-vars.yml | cut -d' ' -f1 > ~/rerun-vars.sha256
test -s ~/rerun-passphrase.sha256
test -s ~/rerun-vars.sha256
echo "digests recorded"
```

```text
digests recorded
```

## 2. Replay step 3 of the guide

The block below is the guide's step-3 block, character for character (`test/ansible-rerun.test.mjs` holds it equal). Run a second time it must leave the file as it is.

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
~/.gaia/ansible-vars.yml already exists; leaving it as it is
600
```

## 3. The variables file is unchanged

```sh
cd ~
# Requires: sha256sum, ~/rerun-vars.sha256, ~/.gaia/ansible-vars.yml
test "$(sha256sum ~/.gaia/ansible-vars.yml | cut -d' ' -f1)" = "$(cat ~/rerun-vars.sha256)"
echo "the vars file is byte-for-byte unchanged"
```

```text
the vars file is byte-for-byte unchanged
```

## 4. Write a second variables file with a different passphrase and audit key

Built the way step 3 builds them: 32 random bytes each, base64-encoded, under `umask 077`, never echoed.

```sh
cd ~
# Requires: ~/.gaia/ansible-vars.yml
umask 077
{
  printf 'gaia_passphrase: "%s"\n' "$(head -c 32 /dev/urandom | base64 -w0)"
  printf 'gaia_audit_hmac_key: "%s"\n' "$(head -c 32 /dev/urandom | base64 -w0)"
} > ~/.gaia/ansible-vars-changed.yml
stat -c '%a' ~/.gaia/ansible-vars-changed.yml
```

```text
600
```

## 5. Play the role again with the changed variables

The same inventory and extra variables as step 4 of the guide, but with the changed variables file. The play must end with `failed=0` and must print the role's warning that the passphrase differs from the passphrase file it kept.

```sh
cd ~/gaia-ansible
# Requires: ./inventory.ini, ~/ansible-venv/bin/ansible-playbook, ~/.gaia/ansible-vars-changed.yml, sudo
~/ansible-venv/bin/ansible-playbook -i inventory.ini site.yml \
  -e gaia_version=0.0.1-rc.17 \
  -e gaia_listen_addr=127.0.0.1:50051 \
  -e "@$HOME/.gaia/ansible-vars-changed.yml" | tee ~/rerun-play.log
grep -q 'failed=0' ~/rerun-play.log
grep -q 'WARNING: gaia_passphrase differs from the passphrase file' ~/rerun-play.log
echo "play finished with failed=0 and printed the warning"
```

```text
play finished with failed=0 and printed the warning
```

## 6. The passphrase file is unchanged and the daemon is unlocked

```sh
cd ~
# Requires: gaia, sudo, sha256sum, ~/rerun-passphrase.sha256
test "$(sudo sha256sum /etc/gaia/passphrase | cut -d' ' -f1)" = "$(cat ~/rerun-passphrase.sha256)"
echo "the passphrase file is byte-for-byte unchanged"
sudo -u gaia gaia status --config /etc/gaia/gaia-config.yaml
```

```text
the passphrase file is byte-for-byte unchanged
Gaia daemon status: unlocked
```

## 7. The role's own tests, on the pinned ansible-core

The repository's role tests (`deploy/ansible/tests/run-role-tests.sh`) run each passphrase and audit-key case as a play on localhost with the `ansible-playbook` the guide installed, not the one on the developer's machine. The runner copied the whole `deploy/ansible` directory to `~/gaia-ansible`, so `tests/` is there. The script installs nothing and prints no secret.

```sh
cd ~
# Requires: ~/gaia-ansible/tests/run-role-tests.sh, ~/ansible-venv/bin/ansible-playbook
ANSIBLE_PLAYBOOK=~/ansible-venv/bin/ansible-playbook bash ~/gaia-ansible/tests/run-role-tests.sh
```

```text
role-tests-ok
```

## 8. Restart the service

```sh
cd ~
# Requires: gaia, sudo
sudo systemctl restart gaia
for i in $(seq 1 30); do
  if sudo -u gaia gaia status --config /etc/gaia/gaia-config.yaml 2> /dev/null | grep -q unlocked; then break; fi
  sleep 2
done
sudo -u gaia gaia status --config /etc/gaia/gaia-config.yaml
```

```text
Gaia daemon status: unlocked
```

## 9. The client still reads its secret

Step 10 of the guide, unchanged.

```sh
cd ~
# Requires: gaia, my-app-creds/my-app.key, client-config.yaml
gaia -c client-config.yaml exec -- sh -c 'echo "database_url has ${#GAIA_PRODUCTION_DATABASE_URL} characters"'
```

```text
database_url has 38 characters
```
