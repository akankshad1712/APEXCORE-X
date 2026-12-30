# Testing Strategy

## Included automated tests
- Go: duplicate/stale heartbeat rejection and increasing sequence acceptance.
- Java: high-resource policy requires approval; normal metrics do not.
- Python: health endpoint, critical signal correlation and no-alert path.

## Run
```bash
make test
```

## Required next tests before production claims
- C agent integration test against a disposable control plane.
- Go concurrent heartbeat race tests (`go test -race ./...`).
- API contract tests across service boundaries.
- Persistence and restart-recovery tests.
- Authentication/authorization negative tests.
- Load, soak, fault-injection and chaos tests.
- Container image scanning and SBOM generation.

Coverage and performance numbers must be generated from actual test runs and recorded with tool versions and commit SHA. Do not invent metrics.
