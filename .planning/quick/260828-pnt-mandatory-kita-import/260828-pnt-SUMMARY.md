---
quick_id: 260828-pnt
slug: mandatory-kita-import
date: 2026-08-28
status: complete
---

# Summary: Kita-Auswahl beim Excel-Import verpflichtend

## Was geändert wurde

**Backend — `internal/api/handlers/providers.go`**
- `import "strings"` ergänzt.
- `opts.KitaIDOverride = strings.TrimSpace(r.FormValue("kita_id"))`; bei leerem
  Wert `writeError(w, 400, "Bitte eine Kita auswählen")` und return.

**Frontend — `frontend/src/views/ProvidersView.vue`**
- Label "Kita (optional)" → "Kita *".
- Platzhalter-Option auf `disabled` (nicht mehr wählbar), Text
  "– Kita auswählen –".
- Hilfetext angepasst: "Alle Einsätze aus dem Excel-File werden dieser Kita
  zugeordnet."
- Submit-Button `:disabled` um `!importDialog.kitaId` erweitert.
- `submitImport`-Guard um `!importDialog.kitaId` erweitert.

## Warum

Der Import scheiterte wiederholt bei den Firlifanz-Files, weil die optionale
Kita-Auswahl auf das leere `kita_mapping` / die uneinheitliche Gruppen-Zeile
zurückfiel. Pflichtauswahl entkoppelt die Kita-Zuordnung vollständig von den
Gruppennamen.

## Verifikation

- `go build ./...` → exit 0
- `vite build` → erfolgreich (ProvidersView neu gebaut)
- Import-Reproduktion vorab: mit Kita-Override werden alle 7 September-Einsätze
  für Natalia bei Firlifanz importiert, Gruppennamen irrelevant.

## Nicht geändert

- Der mapping-basierte Auflösungspfad in `internal/importer/excel.go` bleibt
  bestehen (harmlos, jetzt ungenutzt, da `kita_id` immer gesetzt ist).
