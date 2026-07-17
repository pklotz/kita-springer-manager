---
phase: 03-auswertung-charts-tabelle-export
plan: 05
subsystem: ui
tags: [vue3, csv-export, client-side-only, reports]

# Dependency graph
requires:
  - phase: 03-auswertung-charts-tabelle-export
    provides: "aggregateReport(considered) → { providers, totals } aus Plan 01 (frontend/src/utils/reportAggregate.js)"
provides:
  - "exportReportCsv(considered, meta) — Excel-freundlicher, client-seitiger CSV-Export der Träger→Kita-Auswertung (EXP-01)"
affects: ["ReportsView.vue (CSV-Button, noch nicht verdrahtet — folgt separat)"]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Dedizierter csvNumber-Formatter statt formatHours (formatHours(0) === '' würde 0 mit '–' verwechseln)"
    - "Formel-Injection-Guard (führendes ' vor = + - @) plus RFC-4180-Quoting in einer gemeinsamen escapeCsvField-Funktion"
    - "BOM als \\uFEFF-Escape im Quelltext, niemals als literales unsichtbares Zeichen"

key-files:
  created:
    - frontend/src/utils/csv.js
  modified: []

key-decisions:
  - "Grand-Total-Zeile: Träger/Kita-Spalten bleiben leer (nicht 'Total'-Label) — Plan erlaubte beide Varianten, leer gewählt für Konsistenz mit den ebenfalls leeren Kita-Feldern der Träger-Zeilen"
  - "escapeCsvField wird auf ALLE Felder angewendet (auch numerische/Enum-Felder), nicht nur auf Träger/Kita-Namen — vereinfacht den Code, ist laut Plan-Wortlaut für numerische Felder optional, aber nicht falsch (RFC 4180 erlaubt generelles Quoting)"

requirements-completed: [EXP-01]

# Metrics
duration: ~8min
completed: 2026-07-17
---

# Phase 3 Plan 05: CSV-Export Summary

**Client-seitiger CSV-Export der aggregierten Träger/Kita-Auswertung: identische Zeilen wie die Tabelle (D-13), Excel-freundliches Semikolon/BOM/Komma-Format (D-15), Formel-Injection entschärft (T-03-09), Zeitraum+Filter im Dateinamen (D-14) — kein Backend-Eingriff.**

## Performance

- **Duration:** ~8 min
- **Completed:** 2026-07-17T18:25:37Z
- **Tasks:** 1/1 completed
- **Files modified:** 1 (created)

## Accomplishments

- `frontend/src/utils/csv.js` neu angelegt mit einzigem öffentlichen Export `exportReportCsv(considered, meta)`
- Baut auf `aggregateReport()` aus Plan 01 auf — Träger-Zeile + je eine Kita-Zeile pro Träger, exakt die 11 Spalten `Ebene;Träger;Kita;Einsätze;Stunden;Anteil;Ø Stunden/Einsatz;Plan (h);Ist (h);Abweichung (h);Abweichung (%)`
- Grand-Total-Zeile (`Ebene="Total"`) mit hartkodiertem Anteil `100%` und leerem `Ø Stunden/Einsatz` (da `totals` weder `sharePercent` noch `avgMin` liefert)
- Dedizierter `csvNumber(minutes)`-Formatter: immer eine Nachkommastelle, Komma statt Punkt, `0` wird `"0,0"` statt leer (bewusst NICHT `formatHours` verwendet)
- `escapeCsvField`: Formel-Injection-Schutz (führendes `'` vor `= + - @`) plus RFC-4180-Quoting (`;`/`"`/Zeilenumbruch)
- `slug()`-Helfer mit Umlaut-Transliteration (ä→ae, ö→oe, ü→ue, ß→ss) für den Dateinamen
- Dateiname `auswertung_{fromMonth}_{toMonth}[_{providerSlug}][_{kitaSlug}].csv`
- BOM als `U+FEFF`-Escape voranstellen, `Blob({type:'text/csv;charset=utf-8'})`, eigene Download-Trigger-Sequenz (`createObjectURL`/`a.download`/`click`/`revokeObjectURL`) nach Vorbild von `blobDownload()` in `api/index.js` (nicht importiert, da dort nicht exportiert)
- Fehlerpfad: `try/catch` um die gesamte Export-Logik, ruft im Fehlerfall `showToast('Export fehlgeschlagen — bitte erneut versuchen.', 'error')`

## Task Commits

Each task was committed atomically:

1. **Task 1: csv.js — CSV-Bau, Escaping, Formatierung, Dateiname, Download (EXP-01)** - `6a65775` (feat)

**Plan metadata:** committed separately after this summary (worktree mode — orchestrator finalizes shared metadata)

## Files Created/Modified

- `frontend/src/utils/csv.js` - neu: `exportReportCsv(considered, meta)`, `csvNumber`, `deviationPercent`, `escapeCsvField`, `slug`, `buildRows`, `buildFilename` (alle bis auf `exportReportCsv` modul-intern)

## Decisions Made

- Grand-Total-Zeile lässt `Träger`/`Kita` leer statt ein `"Total"`-Label zu setzen — der Plan-Text erlaubte explizit beide Varianten ("leer (oder Träger='Total'-Label gemaess UI-SPEC)"); leer gewählt, weil das UI-SPEC-Dokument selbst kein konkretes Label vorschreibt und Konsistenz mit den ebenfalls leeren `Kita`-Feldern der Träger-Zeilen wichtiger war als ein zusätzliches Label zu erfinden.
- `escapeCsvField` wird einheitlich auf jedes Feld angewendet statt nur auf Textfelder — RFC 4180 erlaubt generelles Quoting, vereinfacht den Code (ein Aufruf pro Zelle statt Fallunterscheidung Text/Numerik) und ändert das Ausgabeformat für numerische/Enum-Zellen nicht (sie enthalten nie `; " \n` oder ein führendes `= + - @`).
- Sonst keine Abweichungen vom im Plan spezifizierten Verhalten.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Literale unsichtbare BOM-Bytes durch die Escape-Sequenz `U+FEFF` ersetzt**
- **Found during:** Task 1, unmittelbar nach dem initialen Schreiben der Datei
- **Issue:** Beim ersten Schreiben der Datei wurden die BOM-Stelle im Code (`const csvString = '<BOM>' + csvBody`) sowie ein Kommentar versehentlich mit dem literalen unsichtbaren UTF-8-BOM-Byte (`EF BB BF`) statt der geforderten sechs-Zeichen-Escape-Sequenz `U+FEFF` geschrieben — verstösst gegen die explizite Anweisung, niemals ein literales unsichtbares Zeichen im Quelltext abzulegen (Repo-Hook-Risiko).
- **Fix:** `perl -CSD -pi -e 's/\x{FEFF}/\\uFEFF/g' frontend/src/utils/csv.js` ausgeführt, um jedes literale U+FEFF-Byte durch die sechs literalen ASCII-Zeichen `\`, `u`, `F`, `E`, `F`, `F` zu ersetzen. Danach per Hexdump verifiziert, dass keine `EF BB BF`-Bytes mehr in der Datei vorkommen und die Escape-Sequenz als Klartext vorhanden ist.
- **Files modified:** `frontend/src/utils/csv.js`
- **Verification:** `grep -cP "\x{FEFF}" frontend/src/utils/csv.js` → 0 Treffer; `grep -n "uFEFF"` → 2 Treffer (Kommentar + Code-Zeile); Build danach weiterhin grün.
- **Committed in:** `6a65775` (die Korrektur erfolgte vor dem Commit, ist also bereits im finalen Task-Commit enthalten, nicht als separater Fix-Commit)

**2. [Rule 3 - Blocking] `npm ci` im Worktree ausgeführt, um `npm run build` zu ermöglichen**
- **Found during:** Task 1, Build-Verify-Schritt (`cd frontend && npm run build`)
- **Issue:** Git-Worktrees teilen `node_modules` nicht mit dem Hauptrepo; das Verzeichnis fehlte komplett, `vite` war dadurch nicht auffindbar (`sh: vite: command not found`) — bereits aus Plan 01 bekanntes Worktree-Setup-Problem, hier erneut aufgetreten, da jeder Worktree sein eigenes `node_modules` braucht.
- **Fix:** `npm ci` im Worktree-`frontend/`-Verzeichnis ausgeführt — installiert exakt die im vorhandenen `package-lock.json` gepinnten Versionen, keine neue/andere Abhängigkeit hinzugefügt (kein Package-Legitimacy-Gate nötig, da kein neuer Paketname und kein geänderter Lockfile-Inhalt).
- **Files modified:** keine Tracked-Files (`node_modules` ist per `.gitignore` ausgeschlossen, `package-lock.json` unverändert)
- **Verification:** `npm run build` läuft danach fehlerfrei durch (Vite-Build + PWA-Precache), `git status --short` zeigt weiterhin nur `frontend/src/utils/csv.js` als neue Datei
- **Committed in:** N/A (kein Commit nötig — `node_modules` bleibt gitignored, `package-lock.json` unverändert)

---

**Total deviations:** 2 auto-fixed (beide Rule 3 — 1 selbst verursachter Schreibfehler behoben, 1 Umgebungssetup, kein Code-Fix am Plan-Scope)
**Impact on plan:** Kein Einfluss auf den Plan-Scope. Die BOM-Korrektur war notwendig, um die explizite Anti-Invisible-Character-Vorgabe einzuhalten; die `npm ci`-Ausführung war notwendig, um die im Plan geforderte Build-Verifikation überhaupt ausführen zu können.

## Issues Encountered

- Siehe Deviations oben — beide behoben, kein Blocker für den Abschluss des Plans.

## User Setup Required

None - no external service configuration required. `exportReportCsv` ist rein client-seitig, kein Netzwerkaufruf, keine neue Umgebungsvariable.

## Next Phase Readiness

- `exportReportCsv(considered, meta)` steht als fertiger Export bereit, ist aber noch **nicht** in `ReportsView.vue` verdrahtet (kein CSV-Button, kein Aufruf) — das ist laut `03-PATTERNS.md` Teil der Composition in `ReportsView.vue` (CSV-Button + `downloadCsv`-Handler, D-05: "CSV-Button oben in der Filterleiste"), die dieser Plan explizit nicht in seinem `files_modified`-Scope hat (nur `frontend/src/utils/csv.js`).
- Kein Blocker für andere Wave-2-Pläne. Build ist grün (`cd frontend && npm run build` erfolgreich).

---
*Phase: 03-auswertung-charts-tabelle-export*
*Completed: 2026-07-17*

## Self-Check: PASSED

All created files and commit hashes verified present:
- FOUND: frontend/src/utils/csv.js
- FOUND: .planning/phases/03-auswertung-charts-tabelle-export/03-05-SUMMARY.md
- FOUND: 6a65775, adad13f
