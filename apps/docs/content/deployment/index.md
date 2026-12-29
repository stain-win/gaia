---
title: "Deployment"
description: "How to run Gaia as a service: pick a deployment guide, follow it from an empty machine, and end with an unlocked daemon."
---

# Deployment

These guides take you from an empty machine to a running, unlocked Gaia daemon. Each one is tested: a script runs the steps of the guide from an empty directory on each change to Gaia, so a step that stops working fails there before it fails for you. The command lists after the steps, such as those for monitoring, backups and upgrades, are not part of that run.

Every guide ends the same way: the daemon is unlocked from a passphrase file, so a restart needs no human, and a registered client reads a secret over mTLS.

- [Docker Compose](/deployment/docker-compose): choose this when you want the whole stack, daemon, client registration and a sample service, from one `docker compose up`, and Docker is already on the machine. It is the fastest path from nothing to a working deployment.

- [systemd](/deployment/systemd): choose this for a single Linux host without Docker. The daemon runs as an ordinary system service under its own account, a unit starts it at boot and a passphrase file unlocks it with no human involved.

- [Ansible](/deployment/ansible): choose this for several hosts, or hosts you already manage with Ansible. One play installs, initializes and unlocks Gaia on every host in the inventory, and running it again is safe.

There is no guide for Kubernetes. An application that runs there connects as any other client does, with `ca.crt`, its certificate and its key, mounted from a Kubernetes secret, and it has to reach the daemon under a name in the server certificate. See [Identity and mTLS](/concepts#identity-and-mtls).

Whichever you choose, keep two things safe: a backup of the database and the certificates, and, apart from it, the passphrase. A database cannot be opened without its passphrase, and there is no recovery. Each guide says how to back up its deployment.
