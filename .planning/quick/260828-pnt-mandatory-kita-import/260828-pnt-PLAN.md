---
quick_id: 260828-pnt
slug: mandatory-kita-import
date: 2026-08-28
status: complete
---

# Quick Task 260828-pnt: Kita-Auswahl beim Excel-Import verpflichtend machen

## Problem

Beim Excel-Import war die Kita-Auswahl optional ("– Kita aus Excel-Spalte
ermitteln –"). Fehlte sie, versuchte der Importer, pro Tag die Kita aus dem
Gruppennamen (Zeile 3 des Sheets) via `kita_mapping` zu bestimmen. Für den
Provider "Stiftung Kindertagesstätten" ist das Mapping leer, und die
Gruppen-Zeile der Firlifanz-Files ist uneinheitlich (`KG BL`, `KG WU`,
`1.Gruppe`, teils leer). Resultat: Import erzeugte pro Einsatz die Warnung
"Kita konnte nicht ermittelt werden" und importierte 0 Einsätze — trat
wiederholt auf, weil die Kita jedes Mal manuell gewählt werden musste.

## Lösung

Kita-Auswahl zur Pflicht machen. Dann hängt die Zuordnung nie mehr an der
unzuverlässigen Gruppen-Zeile.

## Tasks

1. **Backend** (`internal/api/handlers/providers.go`): `kita_id` trimmen; ist
   der Wert leer → `400 "Bitte eine Kita auswählen"` statt Import zu starten.
2. **Frontend** (`frontend/src/views/ProvidersView.vue`): Kita-Feld als
   Pflichtfeld — Label "Kita *", Platzhalter-Option `disabled`, Submit-Button
   deaktiviert bis Kita gewählt, `submitImport`-Guard ergänzt.

## Verifikation

- `go build ./...` — grün
- `vite build` (Frontend) — grün
- Import ohne Kita → 400; mit Kita (Firlifanz) → September-File importiert
  alle Einsätze unabhängig vom Gruppennamen (vorab reproduziert).
