# Threat Model (MVP)

| Threat | Impact | MVP mitigation | Production work |
|---|---|---|---|
| Spoofed node identity | False telemetry | Input validation only | Mutual TLS and signed identity |
| Replay heartbeat | Incorrect state | Monotonic per-node sequence | Durable sequence state and nonce policy |
| Oversized payload | Resource exhaustion | Go request body limit | Gateway limits and rate limiting |
| Malicious metric values | False incident | Numeric range validation | Schema governance and anomaly bounds |
| Unauthorized approval | Unsafe change | Approval API is demonstrative and unauthenticated | OIDC, RBAC, approval policy, audit retention |
| Service restart | State loss | Documented limitation | PostgreSQL persistence and backups |
| Compromised agent | Fleet risk | No command-execution feature | Signed updates, least privilege, attestation |

## Trust boundaries
1. Edge host to control plane.
2. Control plane to diagnostics/policy services.
3. Operator identity to approval endpoint.
4. Build pipeline to deployable artifacts.

## Explicit non-goals
The MVP does not execute remediation commands, manage kernel modules, implement firmware updates, or provide hardware root-of-trust.
