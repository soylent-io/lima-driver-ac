## ADDED Requirements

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
