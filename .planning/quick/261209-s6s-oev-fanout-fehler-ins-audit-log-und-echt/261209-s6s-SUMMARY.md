---
phase: quick-261209-s6s
plan: 01
status: complete
completed: 2026-12-09
commit: 1bf0b6b
key-files:
  modified:
    - internal/transit/client.go
    - internal/api/handlers/transit.go
  created:
    - internal/transit/client_test.go
    - internal/api/handlers/transit_test.go
---

# Quick 261209-s6s: OeV fanout errors into audit log

The transit client now includes a bounded (200 byte) body snippet in non-200 errors and wraps network errors. The assignment fanout logs `transit.stop.error` per failing stop. It returns 502 "ÖV-API nicht erreichbar" via `upstreamError` when every stop fails. It logs `transit.no_connections` with the pre-filter count when results are empty. It returns 422 when no home stop is set, which also fixes a nil-settings panic. HTTP responses stay generic.

Tests: httptest-based client tests (5) and handler tests A-D (4). `go build`, `go test ./...` and `go vet ./...` pass.

## Deviations

None. `gofmt -l` lists some pre-existing unformatted files that are not part of this change.

## Self-Check: PASSED
