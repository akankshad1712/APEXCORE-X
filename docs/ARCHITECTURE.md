# System Architecture

## Context and boundaries
APEXCORE-X is a fleet-management control-plane learning platform. It receives node telemetry, maintains a latest-known node view, classifies threshold anomalies and separates policy decisions from execution.

## Runtime components
- C agent: Linux process, signal handling, heartbeat cadence and HTTP transport.
- Go control plane: concurrency-safe in-memory registry and REST boundary.
- Python diagnostics: schema-validated signal correlation.
- Java policy service: threshold evaluation, approval transition and audit event list.

## Key sequence
```mermaid
sequenceDiagram
  participant A as C Agent
  participant G as Go Control Plane
  participant P as Python Diagnostics
  participant J as Java Policy
  A->>G: POST heartbeat(sequence N)
  G-->>A: 202 accepted / 409 duplicate
  G->>P: Operator submits metric signals
  P-->>G: severity + evidence
  G->>J: Evaluate policy
  J-->>G: pending approval / no action
  Note over J: Approval is explicit; no remote command execution
```

## Reliability model
- Sequence number rejects stale/duplicate heartbeat submissions per node.
- Stale status is derived from last-seen timestamp (20-second threshold).
- Service health endpoints support container health checks.
- Services fail independently; clients must use bounded timeouts.
- In-memory state is a deliberate MVP limitation. Production requires durable storage and recovery semantics.

## Security model
- Validate request size, IDs and metric bounds.
- No shell execution or arbitrary command channel exists.
- No secrets are committed; environment file is an example only.
- Production requirements: OIDC, service identities, mTLS, RBAC, secret manager, rate limits, signed agent packages, SBOM and vulnerability scanning.
