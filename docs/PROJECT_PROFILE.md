# APEXCORE-X — Engineering Project Profile

## Executive summary
APEXCORE-X is a multi-language distributed edge operations platform. It demonstrates a complete local workflow from Linux-agent telemetry to centralized node state, diagnostics, policy decisions and operator approval records.

## Engineering capability matrix

| Domain | Technologies / concepts | Implemented evidence |
|---|---|---|
| Systems programming | C11, Linux/POSIX signals, process lifecycle, libcurl | Heartbeat agent with CLI configuration and graceful shutdown |
| Backend and control plane | Go, net/http, concurrency, REST, validation | Node registry, heartbeat ingestion, duplicate-sequence rejection, health APIs |
| Enterprise backend | Java 21, Spring Boot, Bean Validation, REST | Policy evaluation, approval transition and audit endpoint |
| Data/diagnostics | Python 3.12, FastAPI, Pydantic | Deterministic signal correlation and severity classification |
| Distributed systems | Idempotency concepts, sequence numbers, stale-state detection, service boundaries | Per-node monotonic heartbeat sequence and independently deployable services |
| API contracts | JSON Schema, Protocol Buffers | Telemetry schema and future gRPC contract |
| DevOps | Docker, Docker Compose, multi-stage builds, GitHub Actions | Four-service local composition and CI jobs |
| Quality | Go tests, JUnit, Pytest, validation and negative paths | Starter unit tests across Go, Java and Python |
| Reliability and security | Health checks, bounded input, human approval, threat modeling | Health/readiness endpoints, payload limits, approval boundary, threat model |

## ATS keyword bank — include only skills you can explain
C, C11, Linux, POSIX, signals, process lifecycle, libcurl, Go, Golang, Java, Java 21, Spring Boot, Python, FastAPI, REST API, HTTP, JSON, Protocol Buffers, gRPC concepts, distributed systems, control plane, edge computing, node registry, heartbeat monitoring, sequence numbers, idempotency, stale-state detection, concurrency, thread safety, API validation, policy engine, audit logging, human-in-the-loop approval, Docker, Docker Compose, GitHub Actions, CI/CD, unit testing, JUnit, Pytest, Go testing, system design, fault tolerance concepts, observability fundamentals, threat modeling, operational runbooks.

## Honest scope labels
**Implemented:** C heartbeat sender, Go in-memory node registry/API, Java policy API and approval/audit flow, Python diagnostics API, container build definitions, Compose topology, starter tests and documentation.

**Contract/design only or future work:** gRPC runtime, Kafka event streaming, PostgreSQL persistence, Redis caching, Kubernetes/Helm, OIDC/RBAC, mTLS, real `/proc` metric collection, production dashboards, automated remediation executor, load/chaos testing.

## Interview discussion prompts
1. Why use a monotonically increasing sequence number for heartbeat replay protection?
2. What race conditions arise when multiple heartbeats update one node concurrently?
3. Why derive stale state from `last_seen` instead of trusting an agent-provided health flag?
4. Why separate diagnosis, policy approval and execution?
5. What changes are required to make the registry durable across restarts?
6. How would Kafka partitioning by `node_id` affect ordering and scaling?
7. How would you secure the agent-to-control-plane channel and operator approval endpoint?
8. Which metrics and SLOs would you define before operating a real fleet?
