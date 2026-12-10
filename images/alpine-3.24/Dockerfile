# Lima-ready image for vmType: ac, with OpenRC. Built by hack/build-images.sh.
FROM docker.io/library/alpine:3.24

RUN apk add --no-cache openrc bash sudo openssh openssh-server-pam sshfs fuse3 \
      iproute2 iptables rsync curl ca-certificates shadow procps less

# BusyBox init runs OpenRC; no gettys (no consoles in a container); rc_sys cleared so
# OpenRC does not skip services as it would in a container; sshd at boot.
RUN sed -i -e '/getty/d' /etc/inittab && \
    sed -i -e 's/^#\?rc_sys=.*/rc_sys=""/' /etc/rc.conf && \
    rc-update add sshd default && \
    sed -i -e 's/^#\?UsePAM.*/UsePAM yes/' /etc/ssh/sshd_config

# Lima's Alpine prep starts acpid, which needs a dev service; an Apple container has no ACPI
# and its /dev comes from vminitd, so acpid is a no-op service here.
RUN printf '%s\n' '#!/sbin/openrc-run' \
      'description="no ACPI in an Apple container; a no-op for Lima'"'"'s Alpine prep"' \
      'start() { return 0; }' >/etc/init.d/acpid && \
    chmod 755 /etc/init.d/acpid

