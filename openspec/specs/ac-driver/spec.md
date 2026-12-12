# ac-driver Specification

## Purpose
What holds for a Lima instance with `vmType: ac`. The plan is in `openspec/reference/ac-driver/`.

## Requirements

### Requirement: The driver builds and installs where Lima finds it

`make build` SHALL produce `lima-driver-ac` for `darwin/amd64` and `darwin/arm64`, and
`make install` SHALL place it in `$(PREFIX)/libexec/lima`, where Lima lists `ac` as an external
VM type.

#### Scenario: Install and discover

- **WHEN** `make install PREFIX=<dir>` runs and `limactl info` runs with `LIMA_DRIVERS_PATH=<dir>/libexec/lima`
- **THEN** `vmTypes` contains `ac` with that path as its location

### Requirement: The driver ships its own boot scripts

The driver SHALL return its Linux boot scripts from `BootScripts()` as `boot.Linux/<name>`, so
a Lima instance with `vmType: ac` gets them without changes to Lima.

#### Scenario: Boot scripts in cidata

- **WHEN** an `ac` instance is started
- **THEN** its `cidata/boot.Linux/` contains the driver's scripts

### Requirement: Instances start from OCI images

For `vmType: ac`, the instance's image SHALL be the `oci://<reference>` in `images[]` for the
instance's arch; the driver SHALL create the container from that reference with `/sbin/init`
as entrypoint and `container machine`'s capability and path flags, without Lima downloading
anything, and SHALL reject any other image location.

#### Scenario: Start from a reference

- **WHEN** `limactl start` runs a template whose `images` hold `oci://local/lima-ubuntu:24.04`
- **THEN** the container `lima-<name>` is created from `local/lima-ubuntu:24.04` and systemd runs as PID 1
- **AND** the instance directory's `image` file is the placeholder, not a downloaded image

#### Scenario: Not an OCI reference

- **WHEN** a template for `vmType: ac` names a rootfs tarball URL
- **THEN** validation fails with an error asking for an `oci://` reference

### Requirement: An ac instance has Lima's lifecycle

An `ac` instance SHALL start to READY, report `Stopped` while its container is stopped or has
no host agent, start again without being re-created, re-read its address after each start,
and on delete remove its container but not its image.

#### Scenario: Stop and start

- **WHEN** a running instance is stopped and started again
- **THEN** `limactl list` shows `Stopped` in between and READY after, with the container's new address

#### Scenario: Host agent gone

- **WHEN** the host agent of a running instance is killed
- **THEN** `limactl list` shows `Stopped`, and `limactl start` brings the instance back to READY

### Requirement: Guest ports reach the Mac

With `vmOpts.ac.kernel` unset (the driver's own guest kernel) or naming a kernel built with
`CONFIG_INET_DIAG`, a TCP port the guest listens on SHALL be forwarded to the same port on the
Mac's `127.0.0.1`, and `host.lima.internal` SHALL resolve in the guest to an address of the Mac.

#### Scenario: Guest server

- **WHEN** a guest process listens on TCP 8091
- **THEN** `http://127.0.0.1:8091/` on the Mac reaches it within a few seconds

### Requirement: Host folders are mounted in an ac instance

With `mountType: virtiofs`, each entry of `mounts` SHALL be mounted at its `mountPoint` in the
guest, read-only unless `writable: true`, from the time the instance first boots; with
`mountType: reverse-sshfs`, Lima SHALL mount them over SSH. Mounts SHALL be fixed when the
instance is created, and a later change SHALL be reported at start.

#### Scenario: Home and a writable folder

- **WHEN** an instance starts with `mounts` `~` (read-only) and `/tmp/lima` (writable)
- **THEN** the guest reads the Mac's home directory at the same path and cannot write to it
- **AND** a file written in the guest's `/tmp/lima` appears in the Mac's `/tmp/lima`

#### Scenario: Mounts changed after create

- **WHEN** `mounts` in an instance's `lima.yaml` differ from those it was created with
- **THEN** `limactl start` logs a warning that the instance must be re-created to apply them

### Requirement: A Lima instance runs as an Apple container

With `lima-driver-ac` in `LIMA_DRIVERS_PATH`, `limactl start --vm-type=ac` SHALL start a Lima
instance as an Apple `container` from a Lima-ready OCI image, and `limactl shell` SHALL open a
shell in it as the host user with passwordless `sudo` and network access, on an Intel Mac with
soylent-io/container and on an Apple silicon Mac with Apple's `container` (Apple silicon untested,
Q8).

#### Scenario: First start

- **WHEN** `limactl start --vm-type=ac` runs with a Lima-ready Ubuntu 24.04 image
- **THEN** the instance reaches `Running`, and `limactl shell <name> -- sudo true` succeeds
- **AND** the shell reaches the internet

#### Scenario: Stop and start again

- **WHEN** a running instance is stopped with `limactl stop` and started with `limactl start`
- **THEN** `limactl list` shows it `Stopped` in between, and it starts without being created again

#### Scenario: Delete

- **WHEN** `limactl delete` runs on a stopped instance
- **THEN** its container no longer appears in `container list --all`

### Requirement: Docker and containerd on ac

The repository SHALL provide templates that run rootful Docker, rootless Docker and rootless
containerd in an `ac` instance, and the Docker socket SHALL be forwarded to the instance
directory on the Mac.

#### Scenario: Docker from the Mac

- **WHEN** an instance from `templates/ac-docker-rootful.yaml` is READY
- **THEN** `docker -H unix://<instance>/sock/docker.sock run --rm hello-world` succeeds on the Mac

#### Scenario: Published port

- **WHEN** a container is run with `-p 8094:80` in an instance whose kernel has `CONFIG_INET_DIAG`
- **THEN** `http://127.0.0.1:8094/` on the Mac reaches it

### Requirement: Lima-ready images for ac

The repository SHALL build Lima-ready OCI images for Ubuntu 26.04 and 24.04, Debian 13,
Fedora 45 and Alpine 3.24, each for `linux/amd64` and `linux/arm64`, and each SHALL boot to
READY as an `ac` instance with the host user's shell, `sudo` and SSH.

#### Scenario: Boot each image

- **WHEN** an `ac` instance is started from one of the images on a host of either arch
- **THEN** it reaches READY and `limactl shell <name> -- sudo true` succeeds

### Requirement: Released driver

Each release SHALL provide `darwin/amd64` and `darwin/arm64` tarballs that, extracted into the
prefix of `limactl`, install the driver where Lima finds it and the templates as
`template:<name>`; the driver SHALL report its version with `--version`.

#### Scenario: Tarball install

- **WHEN** a release tarball is extracted into the prefix of `limactl`
- **THEN** `limactl info` lists `ac` in `vmTypes` and `limactl tmpl copy template:ac -` prints the template

#### Scenario: Homebrew install

- **WHEN** `brew install soylent-io/tap/lima-driver-ac` has run
- **THEN** `limactl info` lists `ac` in `vmTypes`

### Requirement: Colima runs on ac

Colima with `--vm-type ac --runtime docker` SHALL start an `ac` instance from the
`ubuntu:26.04-docker` image and serve Docker through its `colima-<profile>` context.

#### Scenario: Docker through Colima

- **WHEN** `colima start --vm-type ac --runtime docker` has finished on a Mac with `container` and the driver installed
- **THEN** `docker run --rm hello-world` succeeds with the Colima context

### Requirement: The driver's own guest kernel

With `vmOpts.ac.kernel` unset, the driver SHALL boot the guest kernel pinned in
`pkg/driver/ac/kernel.go` from this repository's release, downloaded once and checked against
its pinned digest; `vmOpts.ac.kernel: container` SHALL keep `container`'s default kernel.

#### Scenario: First start

- **WHEN** an instance is created with no `vmOpts.ac.kernel`
- **THEN** `uname -r` in the guest is the pinned kernel release
