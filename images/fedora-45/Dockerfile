# Lima-ready image for vmType: ac. Built by hack/build-images.sh.
FROM registry.fedoraproject.org/fedora:45

ENV container=container

RUN dnf install -y --setopt=install_weak_deps=False \
      systemd systemd-pam dbus-broker openssh-server fuse-sshfs sudo \
      iproute iptables-nft rsync curl ca-certificates procps-ng shadow-utils \
      findutils hostname less && \
    dnf clean all && \
    mkdir -p /etc/sysctl.d

# A fresh machine-id on each container; units that fail in a container masked
# (container's docs/container-machine.md).
RUN : >/etc/machine-id && \
    systemctl set-default multi-user.target && \
    systemctl mask dev-hugepages.mount sys-fs-fuse-connections.mount \
      systemd-update-utmp.service systemd-tmpfiles-setup.service console-getty.service \
      systemd-modules-load.service && \
    systemctl enable sshd
