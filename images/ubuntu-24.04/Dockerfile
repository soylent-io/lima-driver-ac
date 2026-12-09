# Lima-ready Ubuntu 24.04 for vmType: ac: the container-machine example (container
# docs/container-machine.md)
# plus what Lima's boot scripts need (afbjorklund/lima-containers): sudo, sshd, sshfs.
FROM ubuntu:24.04

ENV container container

RUN apt-get update && \
    apt-get install -y \
    dbus systemd systemd-sysv openssh-server sshfs fuse3 sudo \
    iproute2 iputils-ping net-tools curl ca-certificates iptables rsync && \
    apt-get clean && \
    rm -rf /var/lib/apt/lists/*

RUN >/etc/machine-id
RUN >/var/lib/dbus/machine-id

RUN systemctl set-default multi-user.target
RUN systemctl mask \
      dev-hugepages.mount \
      sys-fs-fuse-connections.mount \
      systemd-update-utmp.service \
      systemd-tmpfiles-setup.service \
      console-getty.service
RUN systemctl enable ssh

RUN sed -i -e 's/^AcceptEnv LANG LC_\*$/#AcceptEnv LANG LC_*/' /etc/ssh/sshd_config
