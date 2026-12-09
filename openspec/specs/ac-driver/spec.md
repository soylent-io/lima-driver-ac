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
