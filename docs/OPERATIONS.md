# Operations Runbook

## Startup
1. Copy `.env.example` to `.env`.
2. Run `docker compose up --build`.
3. Check `/healthz` on port 8080 and 8082; check `/actuator/health` on 8081.
4. Check `GET /api/v1/nodes` for the demo agent.

## Common symptoms
- **Agent cannot connect:** verify control-plane container is healthy and service DNS is `control-plane`.
- **409 heartbeat:** agent sequence is not newer than registry state; restart the agent only in this ephemeral demo.
- **Node is stale:** heartbeat has not been received within 20 seconds.
- **Policy returns PENDING_APPROVAL:** one or more resource metrics crossed 85%.
- **Data disappears after restart:** expected in this MVP because state is in memory.

## Shutdown
`docker compose down`

## Incident response checklist
- Preserve request IDs and logs.
- Confirm whether the issue is node-specific or fleet-wide.
- Compare last-seen timestamps and agent versions.
- Do not execute remediation without an approved and implemented execution adapter.
- Record root cause, mitigation and follow-up actions.
