# Roadmap: Kita Springer Manager

**Granularity:** Coarse

## Milestones

- ✅ **v1.0 Pausen-Umstellung** — Phase 1 (verifiziert 2026-05-30)
- 🚧 **v1.1 Auswertung** — Phasen 2–3 (in Arbeit)

## Phases

<details>
<summary>✅ v1.0 Pausen-Umstellung (Phase 1) — verifiziert 2026-05-30</summary>

### Phase 1: Pausen-Dauer-Erfassung

Pausen-Erfassung vollständig von Start/Ende-Zeitpaar auf reine Dauer (Minuten) umgestellt — DB-Migration v12, Backend, PDF und Frontend als vertikaler Schnitt. Requirements DB-01/02, BE-01…04, FE-01…06; Verifikation 6/6 Must-Haves am 2026-05-30. Ergebnis dokumentiert in `.planning/PROJECT.md` unter Validated. Die Phasen-Doku (CONTEXT, PLAN, SUMMARY, VERIFICATION) wurde beim Milestone-Wechsel entfernt und liegt in der Git-Historie: `git show 968412e^:.planning/phases/01-pausen-dauer-erfassung/01-SUMMARY.md`.

</details>

- [x] **Phase 2: Auswertung — Grundlage, Navigation & Filter** - Neue `/reports`-View mit Zeitraum-/Träger-/Kita-Filter und korrekt berechneten Kennzahlen (completed 2026-07-17)
- [ ] **Phase 3: Auswertung — Charts, Tabelle & Export** - Balken-/Verlaufscharts, aufklappbare Träger→Kita-Tabelle mit Soll/Ist-Vergleich und CSV-Export

## Phase Details

### Phase 2: Auswertung — Grundlage, Navigation & Filter

**Goal**: Die Benutzerin erreicht eine neue Auswertungs-View über Kalender und URL, grenzt den Betrachtungszeitraum sowie Träger/Kita ein, und sieht dafür korrekt berechnete Kennzahlen — inklusive Ausweis, wie viele Einsätze geschätzt statt gebucht sind.

**Depends on**: Nichts Blockierendes — baut auf bestehender v1.0-Grundlage auf (`actual_break_minutes`, `assignmentsApi.list`, `time.js`-Helfer)

**Requirements**: NAV-01, NAV-02, FILT-01, FILT-02, FILT-03, FILT-04, FILT-05, FILT-06, CALC-01, CALC-02, CALC-03, CALC-04, CALC-05, TAB-01

**Success Criteria** (what must be TRUE):

  1. Benutzerin öffnet die Auswertung über einen neuen Button neben "Historie" im Kalender-Header, findet sie unter `/reports` und kehrt per Back-Button dorthin zurück, wo sie herkam
  2. Benutzerin wählt den Zeitraum als Monats-Range (Von/Bis) oder per Preset (Dieses Jahr, Letzte 12 Monate, Letztes Jahr) und filtert zusätzlich auf einen Träger sowie eine Kita, wobei die Kita-Auswahl nur Kitas des gewählten Trägers zeigt
  3. Zeitraum und Filter bleiben in der URL erhalten — Reload und Browser-Back stellen denselben Stand wieder her
  4. Benutzerin sieht für den gewählten Zeitraum Total Stunden, Anzahl Einsätze, Ø Stunden pro Einsatz und Anzahl bespielter Kitas, korrekt berechnet aus Ist-Zeiten bzw. — wenn diese fehlen — aus Planzeiten abzüglich Pflichtpause, mit sichtbarem Anteil geschätzter Einsätze; Einsätze ohne eigenen Träger zählen beim Träger ihrer Kita, freie Tage und Zukunfts-Einsätze fließen nicht ein
  5. Liegen im gewählten Zeitraum keine berücksichtigten Einsätze vor, sieht die Benutzerin eine verständliche Leermeldung statt leerer oder falscher Zahlen

**Plans**: 5 plans in 4 waves

Plans:
**Wave 1**

- [x] 02-01-PLAN.md — Rechengrundlage: `utils/provider.js` (effectiveProvider extrahiert) + `utils/hours.js` (Stunden mit Herkunfts-Flag)
- [x] 02-02-PLAN.md — Einstieg: Route `/reports`, Nav-Button neben "Historie", ReportsView-Shell

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 02-03-PLAN.md — Filterleiste: Preset-Chips, Von/Bis, Träger/Kita mit Kaskade, URL-Sync, range-genaues Laden

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 02-04-PLAN.md — Kennzahlen: vier Kacheln, Herkunfts-Zeile, zwei Leerzustände

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 02-05-PLAN.md — Abnahme: Regressionsgate + Human-Verify (320px/D-07)

**Canonical refs:**

- `frontend/src/router/index.js` — neue Route `/reports`
- `frontend/src/views/CalendarView.vue` — neuer Button neben dem bestehenden `/history`-Link (Zeile ~16–19)
- `frontend/src/views/ReportsView.vue` — neue View: Filterleiste, KPI-Kennzahlen, Leerzustand (Grundgerüst für Phase 3)
- `frontend/src/utils/hours.js` — neuer Helfer: Stunden pro Einsatz aus Ist-Zeiten, sonst Planzeiten abzüglich Pflichtpause, mit Herkunfts-Flag (gebucht/geschätzt)
- `frontend/src/utils/provider.js` — `effectiveProvider()` aus `frontend/src/views/WorktimeView.vue` extrahiert (Fallback Kita → Träger bei leerem `provider_id`)
- `frontend/src/utils/time.js` — Re-Use bestehender Helfer: `diffMinutes`, `netWorkMinutes`, `grossWorkMinutes`, `requiredBreakMinutes`
- `frontend/src/api/index.js` — `assignmentsApi.list(from, to)` (bestehend, kein Backend-Change)

**UI hint**: yes

### Phase 3: Auswertung — Charts, Tabelle & Export

**Goal**: Auf der Grundlage aus Phase 2 sieht die Benutzerin die Stundenverteilung visuell, kann sie in einer aufklappbaren Träger→Kita-Tabelle mit Plan/Ist-Vergleich vertiefen, und exportiert die Auswertung als CSV — alles auch auf dem Handy nutzbar.

**Depends on**: Phase 2 (View-Shell, Filter-State, Stunden-/Provider-Helfer)

**Requirements**: CHART-01, CHART-02, CHART-03, CHART-04, CHART-05, TAB-02, TAB-03, TAB-04, TAB-05, EXP-01

**Success Criteria** (what must be TRUE):

  1. Benutzerin sieht die Einsätze pro Kita als absteigend sortiertes Balkenchart in der Farbe des jeweiligen Trägers, mit den Stunden je Kita als Text (Wortlaut nachgezogen gemäß D-02)
  2. Benutzerin sieht die Stunden pro Träger mit Anteil am Gesamtvolumen sowie den Verlauf der Stunden pro Monat, gestapelt nach Träger; beim Zeigen auf ein Chart-Element erscheinen dessen Detailwerte
  3. Benutzerin klappt in der Tabelle eine Trägerzeile auf und sieht dessen Kitas mit Einsätzen, Stunden und Ø Stunden pro Einsatz sowie je Kita/Träger den Vergleich geplante gegen geleistete Stunden mit erkennbarer Abweichung
  4. Benutzerin liest Tabelle und Charts auf dem Handy, ohne horizontal scrollen zu müssen
  5. Benutzerin lädt die aggregierte Auswertung des gewählten Zeitraums als CSV herunter

**Plans**: 6 plans in 3 waves

Plans:
**Wave 1**

- [x] 03-01-PLAN.md — Fundament: `hours.js`-Fix (hasActual Start UND Ende, D-09), geteilte Aggregation `utils/reportAggregate.js`, Tooltip-Composable `composables/useChartTooltip.js`

**Wave 2** *(blocked on Wave 1 completion)*

- [ ] 03-02-PLAN.md — Kita-Chart `ReportsChartKita.vue` (Einsätze-Balken in Trägerfarbe) + REQUIREMENTS.md CHART-01 nachziehen (D-02)
- [ ] 03-03-PLAN.md — Träger-100%-Balken `ReportsChartProvider.vue` + Monats-Verlauf `ReportsChartTrend.vue` (<3-Monats-Gate)
- [ ] 03-04-PLAN.md — Zweistufige Träger→Kita-Tabelle `ReportsTable.vue` mit Plan/Ist-Vergleich, zwei Renderings
- [ ] 03-05-PLAN.md — CSV-Export `utils/csv.js` (Excel-freundlich, Formel-Injektion gehärtet)

**Wave 3** *(blocked on Wave 2 completion)*

- [ ] 03-06-PLAN.md — Integration in `ReportsView.vue` (D-05-Reihenfolge, CSV-Button), WR-01/WR-02, Human-Verify-Abnahme

**Canonical refs:**

- `frontend/src/views/ReportsView.vue` — Einbindung der neuen Chart- und Tabellen-Komponenten
- `frontend/src/components/ReportsChartKita.vue` — neues Balkenchart Stunden/Einsätze pro Kita (Träger-Farbe)
- `frontend/src/components/ReportsChartProvider.vue` — neues Chart Stunden pro Träger + Anteil
- `frontend/src/components/ReportsChartTrend.vue` — neuer gestapelter Monats-Verlauf pro Träger
- `frontend/src/components/ReportsTable.vue` — neue zweistufige Träger→Kita-Tabelle mit Plan/Ist-Vergleich
- `frontend/src/utils/csv.js` — neuer CSV-Export-Helfer für die aggregierte Auswertung
- Referenz, NICHT verändern: `frontend/src/components/WorktimeChart.vue`, `frontend/src/components/WorktimeTable.vue` — Stilvorbild für CSS/SVG-Charts, bleiben für die Einzel-Einsatz-Ansicht unangetastet

**UI hint**: yes

## Progress

**Execution Order:**
Phasen laufen in numerischer Reihenfolge: 2 → 3

| Phase | Milestone | Plans Complete | Status | Completed |
|-------|-----------|----------------|--------|-----------|
| 1. Pausen-Dauer-Erfassung | v1.0 | — | Complete | 2026-05-30 |
| 2. Grundlage, Navigation & Filter | v1.1 | 5/5 | Complete   | 2026-07-17 |
| 3. Charts, Tabelle & Export | v1.1 | 1/6 | In Progress|  |

## Requirement Coverage

| Requirement | Phase | Status |
|-------------|-------|--------|
| NAV-01 | Phase 2 | Pending |
| NAV-02 | Phase 2 | Pending |
| FILT-01 | Phase 2 | Pending |
| FILT-02 | Phase 2 | Pending |
| FILT-03 | Phase 2 | Pending |
| FILT-04 | Phase 2 | Pending |
| FILT-05 | Phase 2 | Pending |
| FILT-06 | Phase 2 | Pending |
| CALC-01 | Phase 2 | Pending |
| CALC-02 | Phase 2 | Pending |
| CALC-03 | Phase 2 | Pending |
| CALC-04 | Phase 2 | Pending |
| CALC-05 | Phase 2 | Pending |
| TAB-01 | Phase 2 | Pending |
| CHART-01 | Phase 3 | Pending |
| CHART-02 | Phase 3 | Pending |
| CHART-03 | Phase 3 | Pending |
| CHART-04 | Phase 3 | Pending |
| CHART-05 | Phase 3 | Pending |
| TAB-02 | Phase 3 | Pending |
| TAB-03 | Phase 3 | Pending |
| TAB-04 | Phase 3 | Pending |
| TAB-05 | Phase 3 | Pending |
| EXP-01 | Phase 3 | Pending |

**Coverage:** 24/24 v1.1 requirements mapped ✓

---
*Roadmap v1.1 created: 2026-07-16*
