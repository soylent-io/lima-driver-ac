# Lima-ready image for vmType: ac. Built by hack/build-images.sh.
FROM docker.io/library/ubuntu:24.04

ENV container=container

RUN apt-get update && \
    DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      systemd systemd-sysv libpam-systemd dbus openssh-server sshfs fuse3 sudo \
      iproute2 iptables rsync curl ca-certificates procps less  && \
    apt-get clean && rm -rf /var/lib/apt/lists/*

# A fresh machine-id on each container; units that fail in a container masked
# (container's docs/container-machine.md).
RUN : >/etc/machine-id && rm -f /var/lib/dbus/machine-id && \
    systemctl set-default multi-user.target && \
    systemctl mask dev-hugepages.mount sys-fs-fuse-connections.mount \
      systemd-update-utmp.service systemd-tmpfiles-setup.service console-getty.service \
      systemd-modules-load.service && \
    systemctl enable ssh

RUN sed -i -e 's/^AcceptEnv LANG LC_\*$/#AcceptEnv LANG LC_*/' /etc/ssh/sshd_config
