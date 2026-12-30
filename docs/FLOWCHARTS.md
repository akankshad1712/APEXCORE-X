# Platform Flowcharts

## Heartbeat and node state
```mermaid
flowchart TD
  A[Agent starts] --> B[Build heartbeat with sequence]
  B --> C[POST to Go control plane]
  C --> D{Payload valid?}
  D -- No --> E[422 validation error]
  D -- Yes --> F{Sequence newer?}
  F -- No --> G[409 duplicate or stale]
  F -- Yes --> H[Update node registry]
  H --> I[Return 202 accepted]
  H --> J{Last seen older than threshold?}
  J -- Yes --> K[Expose STALE state]
  J -- No --> L[Expose HEALTHY state]
```

## Policy and safe recovery
```mermaid
flowchart TD
  A[Metrics or incident evidence] --> B[Diagnostics correlation]
  B --> C{Threshold exceeded?}
  C -- No --> D[INFO: continue monitoring]
  C -- Yes --> E[Generate recommendation]
  E --> F[Java policy evaluation]
  F --> G{Risk threshold met?}
  G -- No --> H[NO_ACTION]
  G -- Yes --> I[PENDING_APPROVAL]
  I --> J[Operator reviews evidence]
  J --> K{Approve?}
  K -- No --> L[Leave pending / reject in future extension]
  K -- Yes --> M[Record APPROVED audit event]
  M --> N[Execution adapter is future scope]
```

## Engineering delivery lifecycle
```mermaid
flowchart LR
  R[Requirements] --> A[Architecture + threat model]
  A --> C[Contracts]
  C --> I[Incremental implementation]
  I --> T[Unit + integration tests]
  T --> O[Observability + operations]
  O --> V[Load, chaos and security validation]
  V --> P[Production readiness review]
```
