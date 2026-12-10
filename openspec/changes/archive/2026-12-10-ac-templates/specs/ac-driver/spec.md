## ADDED Requirements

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
