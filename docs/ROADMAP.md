# Engineering Roadmap

## Milestone 1 — Local functional MVP (implemented in this repository)
C heartbeat agent, Go registry API, Java policy evaluation/approval, Python diagnostics, contracts, Docker Compose and starter tests.

## Milestone 2 — Durable event architecture
- PostgreSQL schema and migrations for nodes, heartbeats, decisions and audit events.
- Kafka/Redpanda topic design, partition key by node ID, consumer groups and retry/DLQ policy.
- Idempotent event consumer with persisted sequence and deduplication key.
- Outbox pattern for policy/audit event publication.

## Milestone 3 — gRPC runtime
- Generate stubs from `contracts/proto/control_plane.proto`.
- Add mTLS gRPC listener and backward-compatible HTTP gateway.
- Contract compatibility checks in CI.

## Milestone 4 — Production security
- OIDC operator login, RBAC, service identity, mTLS and managed secrets.
- Signed agent binaries, SBOM, dependency scanning and provenance.
- Rate limits, quotas, audit retention and data minimization.

## Milestone 5 — Fleet-grade operations
- Kubernetes manifests/Helm, HPA, PodDisruptionBudgets and NetworkPolicies.
- Prometheus metrics, OpenTelemetry traces, Grafana dashboards and alert rules.
- Chaos tests, recovery objectives, load and soak testing.
- Runbooks, SLOs and disaster-recovery exercises.

## Milestone 6 — Real Linux telemetry
- Collect CPU, memory, disk, network and process metrics from `/proc` and `/sys`.
- Add bounded queues, backoff with jitter and local disk spool.
- Harden systemd service, least-privilege user and signed update process.
