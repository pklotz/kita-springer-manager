---
phase: quick-260619-c5p
plan: 01
subsystem: transit
tags: [transit, filtering, vue, go, settings]
requires: []
provides:
  - "TransitPrefs.AllowModes (allow_modes) system default for transit mode filtering"
  - "internal/transit mode mapping + two-stage connection filter"
  - "TransitModeToggle.vue reusable four-chip v-model component"
affects:
  - internal/api/handlers/transit.go
  - frontend/src/views/SettingsView.vue
  - frontend/src/views/AssignmentView.vue
tech-stack:
  added: []
  patterns:
    - "Two-stage filter: coarse opendata.ch transportations[] pre-filter + precise per-leg Go pass"
    - "Ephemeral per-Einsatz override via query param, system default via Settings"
key-files:
  created:
    - internal/transit/modes.go
    - internal/transit/modes_test.go
    - frontend/src/components/TransitModeToggle.vue
  modified:
    - internal/models/settings.go
    - internal/transit/client.go
    - internal/api/handlers/transit.go
    - frontend/src/views/SettingsView.vue
    - frontend/src/views/AssignmentView.vue
decisions:
  - "AllowModes replaces ExcludeTypes (no migration — TransitPrefs marshalled as opaque JSON blob; old exclude_types simply ignored)"
  - "Unknown/empty category maps to zug catch-all so unmapped rail is not silently dropped"
  - "S-Bahn and Zug both collapse to opendata train token; separation enforced by precise per-leg filter only"
  - "Over-fetch limit*3 (min 12) when filter active so trim-to-limit still has enough after dedupe"
metrics:
  duration: ~25m
  completed: 2026-06-19
---

# Quick Task 260619-c5p: ÖV-Verkehrsmittel-Filter (Bus/Tram/S-Bahn/Zug) Summary

Two-level transit-mode filter (system default in Settings + ephemeral per-Einsatz override) using a coarse opendata.ch `transportations[]` pre-filter plus a precise per-leg Go pass so S-Bahn is separable from long-distance trains.

## What Was Built

### Task 1 — Backend (commits d5bef13 test / 4d039db feat)
- `internal/models/settings.go`: `TransitPrefs.ExcludeTypes` replaced by `AllowModes []string` (`allow_modes`). No schema migration — settings are stored as an opaque JSON blob, so legacy `exclude_types` keys are silently ignored.
- `internal/transit/modes.go`:
  - `CategoryToMode` — case-insensitive opendata category → app mode (`T→tram`, `B→bus`, `S/SN→s-bahn`, `IC/ICE/IR/RE/R/EC→zug`, unknown/empty → `zug` catch-all).
  - `NormalizeModes` — drops unknown tokens, de-dupes; empty or all-four collapses to "filter inactive".
  - `CoarseTransportations` — app modes → opendata tokens (`s-bahn`+`zug`→`train`, deduped).
  - `FilterConnections` — keeps a connection only if every Journey-bearing section maps to an allowed mode; walk sections ignored.
- `internal/transit/client.go`: `GetConnections` gained a `transportations []string` parameter (repeated query param; empty = unchanged behaviour).
- `internal/api/handlers/transit.go`: parses `modes` query param (ephemeral override) with fallback to `Settings.TransitPrefs.AllowModes`; when the filter is active, sends the coarse pre-filter to every upstream call, over-fetches (`limit*3`, min 12 in fanout), then applies the precise `FilterConnections` before existing dedupe/sort/trim. Both the direct from/to branch and the assignment fanout branch are covered.
- `internal/transit/modes_test.go`: table-driven tests for all four helpers (mapping, normalize, coarse, per-leg keep/drop incl. walk-only).

### Task 2 — Frontend (commit 399c8ad)
- `frontend/src/components/TransitModeToggle.vue`: presentational four-chip `v-model` component (Bus/Tram/S-Bahn/Zug); emits fresh arrays, never mutates the prop; brand styling for selected, neutral for unselected.
- `frontend/src/views/SettingsView.vue`: replaced the "ÖV-Präferenzen" placeholder with an "ÖV-Verkehrsmittel" card bound to `form.transit_prefs.allow_modes`; form default and reload mapping updated to `allow_modes` (array-coerced).
- `frontend/src/views/AssignmentView.vue`: ephemeral `selectedModes` ref initialised from the system default on load; renders `<TransitModeToggle>` in the connection controls; passes `modes` only when non-empty; `watch(selectedModes)` re-loads connections on change.

## Verification

- `go test ./internal/transit/` → ok (all mode/filter tests pass).
- `CGO_ENABLED=0 go build ./...` → exit 0 (with frontend `dist/` present).
- `npm run build` in `frontend/` → built successfully; `TransitModeToggle` emitted as its own chunk.

## TDD Gate Compliance

- RED: `d5bef13` test commit — tests failed (undefined helpers) before implementation. Confirmed.
- GREEN: `4d039db` feat commit — implementation makes tests pass.
- REFACTOR: not needed (implementation was clean on first pass).

## Deviations from Plan

None — plan executed exactly as written. Task 1 (`tdd="true"`) was split into the prescribed RED test commit and GREEN feat commit.

## Threat Model Adherence

- T-c5p-01 (Tampering, `modes` param): mitigated — `NormalizeModes` drops unknown tokens; only the four known modes map to opendata `transportations`, so arbitrary input cannot reach upstream.
- T-c5p-02 (DoS, over-fetch): accepted — bounded `max(limit*3, 12)` per stop, single-user app.
- T-c5p-03 (Info disclosure): unchanged — existing `upstreamError`/`writeError` German-only helpers.
- T-c5p-SC (supply chain): no new dependencies added.

No new threat surface introduced beyond the registered `modes` query param.

## Known Stubs

None.

## Self-Check: PASSED

- FOUND: internal/transit/modes.go
- FOUND: internal/transit/modes_test.go
- FOUND: frontend/src/components/TransitModeToggle.vue
- FOUND commit d5bef13 (test/RED)
- FOUND commit 4d039db (feat/GREEN backend)
- FOUND commit 399c8ad (feat frontend)
