## ADDED Requirements

### Requirement: Colima runs on ac

Colima with `--vm-type ac --runtime docker` SHALL start an `ac` instance from the
`ubuntu:26.04-docker` image and serve Docker through its `colima-<profile>` context.

#### Scenario: Docker through Colima

- **WHEN** `colima start --vm-type ac --runtime docker` has finished on a Mac with `container` and the driver installed
- **THEN** `docker run --rm hello-world` succeeds with the Colima context
