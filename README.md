# APEXCORE X
**Owner:** Akanksha Deshmukh  
**Project:** Distributed Infrastructure Intelligence, Edge Orchestration & Verified Recovery Platform

A systems-engineering platform for simulated Linux edge fleets. It explores telemetry collection, distributed control, event reliability, incident evidence correlation, policy-controlled remediation and verifiable recovery.

## Real-world problem
Industrial and telecom edge fleets face intermittent connectivity, resource exhaustion, process crashes, configuration drift, duplicate/out-of-order telemetry, unsafe rollouts and difficult incident reconstruction.

## Engineering principles
- Explicit invariants and state machines
- Failure-domain isolation and bounded retries
- Idempotent event processing
- Desired-state reconciliation
- Least privilege and auditable operations
- Human approval for high-impact remediation
- Reproducible tests and measured benchmarks

## Status
This is an engineering starter with architecture documents and a runnable Go/Python vertical-slice foundation. It is NOT a completed production platform. Implement and verify each subsystem before claiming it as completed.

## Quick start
Requirements: Go 1.22+, Python 3.11+.
```bash
cd control-plane
go test ./...
go run ./cmd/apexcore-control
```
In another terminal:
```bash
cd services/diagnostics-python
python -m venv .venv
pip install -r requirements.txt
PYTHONPATH=. python -m pytest -q
```
The Go API listens on `:8080`. It provides `/healthz`, `/readyz`, `/api/v1/nodes`, and a starter heartbeat endpoint. The initial registry is in-memory and is not production-ready.

See `docs/` for requirements, architecture, threat model and roadmap. Remediation is simulation-only by default. Never connect this prototype to production infrastructure.
