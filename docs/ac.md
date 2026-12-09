# vmType: ac

> **Warning:** experimental.

`ac` runs a Lima instance as an Apple container: one Virtualization.framework VM created by
`container` from an OCI image, with the image's `/sbin/init` as PID 1.

## Images

`images[].location` is an OCI reference with the `oci://` scheme, one per arch; Lima does not
download it, `container` pulls it on first start. The image must be Lima-ready: `/sbin/init`
(systemd or OpenRC), `sshd`, `sudo`, `sshfs`; see `images/ubuntu-24.04/Dockerfile`.

```yaml
vmType: ac
images:
- location: "oci://local/lima-ubuntu:24.04"
  arch: "x86_64"
```

The container is created with `container machine`'s flags
(`--cap-add ALL --masked-path NONE --read-only-path NONE`) so that systemd can run.
Deleting the instance keeps the image.
