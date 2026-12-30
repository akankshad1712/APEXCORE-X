# ADR 0001: HTTP/JSON for the first runnable increment
Status: Accepted

The MVP uses HTTP/JSON to keep local bring-up straightforward and inspectable. A protobuf contract is included to define a future gRPC boundary. gRPC runtime is deliberately deferred until generated code, compatibility checks, authentication and integration tests are added.
