---
phase: quick-261004-g9c
plan: 01
status: complete
requirements: [SEC-QUICK-261004]
commits: [ed455d8, 4ca2526, e79147d]
---

# Quick 261004-g9c: Security fixes Summary

Go modules bumped (excelize 2.11.0 removes reachable vuln), `npm audit fix` applied without --force, CI Grype scans decoupled plus npm audit step.

## Final Go module versions
| Module | Version |
|---|---|
| github.com/xuri/excelize/v2 | v2.11.0 |
| golang.org/x/net | v0.59.0 |
| golang.org/x/crypto | v0.57.0 |
| golang.org/x/text | v0.42.0 |
| github.com/PuerkitoBio/goquery | v1.13.0 |

- `go build ./...` exit 0, `go test ./...` exit 0, `make lint` exit 0.
- `make govulncheck` exit 0: "Your code is affected by 0 vulnerabilities" (4 in imported packages + 1 in required modules, not called).

## npm audit
- Before: 17 vulnerabilities (2 low, 1 moderate, 14 high).
- After `npm audit fix` (no --force): 5 high remain. Build succeeds (exit 0); tailwindcss 3.4.19, range `^3.4.0` unchanged.
- `npm audit --omit=dev --audit-level=high`: exit 0, 0 vulnerabilities (prod deps clean).

| Package | Severity | Advisory | Scope | Why unfixed |
|---|---|---|---|---|
| braces | high | GHSA-vfj7-8cjw-p6xm (stack exhaustion DoS) | dev-only | fix needs tailwindcss 4 (--force) |
| chokidar, micromatch, fast-glob | high | transitive via braces | dev-only | same |
| tailwindcss <=3.4.19 | high | depends on the above | dev-only | same, major bump |

## Commits
- ed455d8 Security: Go-Module (go.mod, go.sum, CLAUDE.md, Dockerfile)
- 4ca2526 Security: npm audit fix (frontend/package-lock.json)
- e79147d Security: CI-Workflow (.github/workflows/security.yml)

Not pushed.

## Deviations
- **[Rule 3 - Blocking]** Dependency upgrades raised the `go` directive in go.mod from 1.25.0 to 1.26.0 (local toolchain go1.27.1). The Dockerfile's `golang:1.25-alpine` would fail to build, so it was bumped to `golang:1.26-alpine`, and the CLAUDE.md Go version row to 1.26 as well. CI uses `go-version: stable`, so it is unaffected.
- YAML validation: ruby failed (Bad CPU type), and python yaml, node yaml and actionlint were unavailable. The workflow edit was checked by eye only (indentation copied from the neighbouring steps). Verify on first CI run.
- package.json was unchanged by npm audit fix; only the lockfile was committed.

## Known Stubs
None.

## Self-Check: PASSED
