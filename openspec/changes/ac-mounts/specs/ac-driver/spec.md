## ADDED Requirements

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
