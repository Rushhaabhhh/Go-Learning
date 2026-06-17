# Track 05 — Production `net/http` Services & Binary TCP Framing

Demonstrates zero-dependency Go networking patterns using the standard library:

- [middleware.go](middleware.go) — Composable `Chain` middleware: `WithRequestID`, panic-safe `WithRecovery`, structured `slog` `WithLogging`, and `WithRateLimit`.
- [server.go](server.go) — Go 1.22+ `http.ServeMux` method/wildcard REST API (`GET /tasks/{id}`), strict JSON decoding (`MaxBytesReader` + `DisallowUnknownFields`), and hardened `NewProductionServer` timeouts.
- [tcp_framed.go](tcp_framed.go) — Length-prefixed 4-byte big-endian binary TCP framing (`WriteFrame` / `ReadFrame`) and live loopback echo server.
- [http_net_test.go](http_net_test.go) — `httptest` and loopback TCP integration tests.

```bash
go test -race -v ./05-http-and-networking/...
```
