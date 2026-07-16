# Kita Springer Manager

## What This Is

Kita Springer Manager ist eine selbst-gehostete Einsatzplanungs-App für Kita-Springerinnen in Bern. Sie verwaltet Einsätze bei verschiedenen Kitas, Anbieter-Importe (Excel), Arbeitszeitnachweise (PDF), Fahrverbindungen und Kalender-Exporte. Die App besteht aus einem Go-Backend mit eingebettetem Vue 3 Frontend und SQLite-Datenbank.

## Core Value

Die tatsächlich geleistete Arbeit der Springerin korrekt erfassen und belegbar sichtbar machen — pro Einsatz, pro Kita, pro Träger.

## Current Milestone: v1.1 Auswertung

**Goal:** Sichtbar machen, wie oft und wie lang die Springerin in welcher Kita im Einsatz war — aggregiert auf Träger, über frei wählbare Zeiträume.

**Target features:**
- Neue View `/reports`, erreichbar über einen Button neben "Historie"
- Filter auf Monats-Range (Von/Bis mit Presets), Träger und Kita
- Charts: Stunden pro Kita, Stunden pro Träger, Einsätze pro Kita, Verlauf pro Monat
- Zweistufige Tabelle Träger → Kita mit Einsätzen, Stunden, Ø h/Einsatz und Anteil
- Stunden aus Ist-Zeiten, Fallback auf Planzeiten abzüglich Pflichtpause, Herkunft ausgewiesen

## Requirements

### Validated

- ✓ Einsatz-Verwaltung (erstellen, bearbeiten, löschen) — bestehend
- ✓ Anbieter-Management mit Farben und Excel-Konfiguration — bestehend
- ✓ Kita-Datenbank mit ÖV-Haltestellen und Geocoding — bestehend
- ✓ Arbeitszeitnachweis als PDF (gruppiert nach Anbieter) — bestehend
- ✓ Kalender-Export (iCal) mit Download-Token — bestehend
- ✓ HTTP Basic Auth mit bcrypt, Setup-Flow — bestehend
- ✓ Swiss ArG Art. 15 Pausen-Logik (legalMinBreakMinutes) — bestehend
- ✓ Provider-Default `min_break_minutes` — bestehend
- ✓ DB-Migration `actual_break_start/end` → `actual_break_minutes INTEGER` (v12) — v1.0, Phase 1
- ✓ Go-Model und Store auf ein Dauer-Feld umgestellt, Bestandsdaten migriert — v1.0, Phase 1
- ✓ Quick-Pick Buttons (0/15/30/45/60 min) mit Provider-Default statt zwei TimeSelect — v1.0, Phase 1
- ✓ Netto-Arbeitszeit als `(end − start) − break_minutes` — v1.0, Phase 1
- ✓ PDF-Export zeigt Pause als Dauer ("30 min") — v1.0, Phase 1
- ✓ WorktimeTable und HistoryView zeigen Pause als Dauer — v1.0, Phase 1

### Active

Siehe `.planning/REQUIREMENTS.md` — Requirements für v1.1 Auswertung.

### Out of Scope

- Exakte Pausenuhrzeit (Start/Ende) aufzeichnen — Dauer ist das Einzige was gesetzlich und abrechnungstechnisch relevant ist
- Mehrere Pausen pro Einsatz — eine Pause pro Einsatz ist ausreichend
- Automatische Pausen-Vorschläge basierend auf Arbeitszeit — bestehende Compliance-Anzeige im UI reicht

## Context

**Bestehende Codebase:**
- Backend: Go 1.25, chi router, SQLite (modernc — kein CGO)
- Frontend: Vue 3 + Pinia + Tailwind, axios mit Basic-Auth-Interceptor
- Pause: `actual_break_minutes INTEGER NOT NULL DEFAULT 0` auf `assignments` (seit v1.0, Migration v12)
- Provider-Default: `min_break_minutes INTEGER` auf `providers`
- `time.js` hat `diffMinutes()`, `netWorkMinutes()`, `grossWorkMinutes()`, `formatHours()`, `formatHm()`, `legalMinBreakMinutes()`, `requiredBreakMinutes()`

**Relevant für v1.1 Auswertung:**
- `GET /api/assignments?from=&to=` liefert Einsätze inklusive eingebettetem `kita` und `provider` — reicht für die Auswertung, kein neuer Endpoint nötig
- Aggregation passiert im Frontend, wie bereits in `HistoryView.vue` und `WorktimeView.vue`; Größenordnung ~250 Einsätze/Jahr
- Träger-Farben (`provider.color_hex`) sind das durchgängige Farbschema für Charts
- `provider_id` ist bei manuellen Einsätzen leer → Fallback auf den Träger der Kita (`effectiveProvider` in `WorktimeView.vue`, gehört nach `utils/`)
- `WorktimeChart.vue` ist auf Tage eines Monats verdrahtet, `WorktimeTable.vue` auf Einzeleinsätze — beide für aggregierte Auswertungen nicht wiederverwendbar

**Swiss ArG Pausen-Regeln (implementiert in `legalMinBreakMinutes`):**
- >5.5h Arbeitszeit → mind. 15 min
- >7h → mind. 30 min
- >9h → mind. 60 min

## Constraints

- **Kein CGO**: `modernc.org/sqlite` — bleibt so
- **Single-User**: Keine Multi-Tenancy-Überlegungen nötig
- **Kein neues Chart-Framework**: Charts werden wie `WorktimeChart.vue` als CSS/SVG in Vue gebaut — keine neue Dependency
- **Kein Backend-Eingriff in v1.1**: Keine Migration, kein neuer Handler, kein neuer Store — die Auswertung ist rein Frontend

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Dauer statt Zeitraum | Gesetzliche Anforderungen und Abrechnung brauchen nur Dauer; exakte Uhrzeit fügt nur UX-Reibung hinzu | ✓ Umgesetzt v1.0, Phase 1 |
| Quick-Pick Buttons (0/15/30/45/60) | Häufigste Werte mit einem Klick; Provider-Default vorausgefüllt | ✓ Umgesetzt v1.0, Phase 1 |
| PDF zeigt "30 min" statt Zeitbereich | Einfacher und klarer für Arbeitszeitnachweise | ✓ Umgesetzt v1.0, Phase 1 |
| Automatische Migration bestehender Daten | Bestehende break_start/end → Minuten umgerechnet; kein Datenverlust | ✓ Umgesetzt v1.0, Phase 1 (Migration v12) |
| Auswertung aggregiert im Frontend | `GET /api/assignments?from=&to=` liefert bereits alles inkl. kita/provider; ~250 Einsätze/Jahr sind trivial — ein Backend-Endpoint wäre unnötige Komplexität | — Pending (v1.1) |
| Planzeit-Fallback mit Pausenabzug | Ist-Zeiten sind netto; Planzeiten ohne Pausenabzug würden ungebuchte Einsätze systematisch länger erscheinen lassen | — Pending (v1.1) |
| Herkunft der Stunden ausweisen | Auswertung darf nicht vorgeben, belastbarer zu sein als die Datenlage — geschätzte Anteile werden benannt | — Pending (v1.1) |

## Evolution

Dieses Dokument entwickelt sich bei Phasenübergängen und Milestone-Abschlüssen.

**Nach jedem Phasenübergang** (via `/gsd-transition`):
1. Ungültig gewordene Requirements? → In Out of Scope verschieben mit Begründung
2. Validierte Requirements? → In Validated verschieben mit Phasen-Referenz
3. Neue Requirements aufgetaucht? → In Active ergänzen
4. Entscheidungen zu dokumentieren? → In Key Decisions eintragen
5. "What This Is" noch aktuell? → Anpassen wenn abgedriftet

**Nach jedem Milestone** (via `/gsd:complete-milestone`):
1. Vollständige Überprüfung aller Abschnitte
2. Core Value prüfen — noch die richtige Priorität?
3. Out of Scope auditieren — Begründungen noch valide?
4. Context mit aktuellem Stand aktualisieren

---
*Last updated: 2026-07-16 — Start Milestone v1.1 Auswertung; v1.0-Requirements nach Validated nachgezogen*
