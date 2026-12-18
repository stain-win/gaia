# The systemd environment of the guide runner (D-18): a Debian 12 host that boots
# systemd as PID 1, so a guide that installs and starts a unit is executed the way a
# reader runs it. scripts/run-guide.mjs builds this image as gaia-guide-systemd:local
# and starts it privileged, with the host's cgroup tree mounted, only for a spec with
# `env: systemd`. Every guide block then runs as `reader`, a non-root user with
# passwordless sudo, through `docker exec`.
#
# Packages: systemd and sudo for the unit and privilege steps; curl, ca-certificates
# and tar for a guide's download step; python3 and python3-venv for the Ansible guide.
FROM debian:12

ENV container=docker \
    DEBIAN_FRONTEND=noninteractive

RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      systemd systemd-sysv sudo curl ca-certificates tar python3 python3-venv \
 && rm -rf /var/lib/apt/lists/* \
 && useradd --create-home --shell /bin/bash reader \
 && echo 'reader ALL=(ALL) NOPASSWD:ALL' > /etc/sudoers.d/reader \
 && chmod 0440 /etc/sudoers.d/reader

STOPSIGNAL SIGRTMIN+3

CMD ["/sbin/init"]
