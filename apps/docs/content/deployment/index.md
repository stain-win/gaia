---
title: "Deployment"
description: "How to run Gaia as a service: pick a deployment guide, follow it from an empty machine, and end with an unlocked daemon."
---

# Deployment

These guides take you from an empty machine to a running, unlocked Gaia daemon. Each one is tested: a script runs every command on the page from an empty directory on each change to Gaia, so a command that stops working fails there before it fails for you.

Every guide ends the same way: the daemon is unlocked from a passphrase file, so a restart needs no human, and a registered client reads a secret over mTLS.

- [Docker Compose](/deployment/docker-compose): choose this when you want the whole stack, daemon, client registration and a sample service, from one `docker compose up`, and Docker is already on the machine. It is the fastest path from nothing to a working deployment.

- [systemd](/deployment/systemd): choose this for a single Linux host without Docker. The daemon runs as an ordinary system service under its own account, a unit starts it at boot and a passphrase file unlocks it with no human involved.

- [Ansible](/deployment/ansible): choose this for several hosts, or hosts you already manage with Ansible. One play installs, initializes and unlocks Gaia on every host in the inventory, and running it again is safe.
