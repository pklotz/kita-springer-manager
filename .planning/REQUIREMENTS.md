# Requirements: Kita Springer Manager — v1.1 Auswertung

**Defined:** 2026-07-16
**Core Value:** Die tatsächlich geleistete Arbeit der Springerin korrekt erfassen und belegbar sichtbar machen — pro Einsatz, pro Kita, pro Träger.

> Die Requirements des abgeschlossenen Milestones v1.0 (Pausen-Umstellung, DB-01…FE-06) sind ausgeliefert und verifiziert. Sie stehen als Validated in `.planning/PROJECT.md`; ihr Wortlaut liegt in der Git-Historie.

## v1.1 Requirements

### Navigation & Einstieg

- [ ] **NAV-01**: Benutzerin öffnet die Auswertung über einen Button neben "Historie" im Kalender-Header
- [ ] **NAV-02**: Benutzerin ruft die Auswertung direkt unter `/reports` auf und kehrt per Back-Button dorthin zurück, wo sie herkam

### Zeitraum & Filter

- [x] **FILT-01**: Benutzerin wählt den Auswertungszeitraum als Monats-Range (Von-Monat / Bis-Monat)
- [x] **FILT-02**: Benutzerin wählt einen Zeitraum per Preset (Dieses Jahr, Letzte 12 Monate, Letztes Jahr)
- [x] **FILT-03**: Benutzerin filtert die Auswertung auf einen Träger
- [x] **FILT-04**: Benutzerin filtert die Auswertung auf eine Kita, wobei die Kita-Auswahl nur Kitas des gewählten Trägers anbietet
- [x] **FILT-05**: Zeitraum und Filter bleiben in der URL erhalten, sodass Reload und Back-Button den Stand wiederherstellen
- [ ] **FILT-06**: Benutzerin sieht eine verständliche Meldung, wenn im gewählten Zeitraum keine Einsätze liegen

### Stundenlogik

- [ ] **CALC-01**: Stunden eines Einsatzes stammen aus den erfassten Ist-Zeiten abzüglich der erfassten Pause
- [ ] **CALC-02**: Fehlt die Stundenbuchung, werden die geplanten Zeiten abzüglich der Pflichtpause (gesetzliches bzw. Träger-Minimum) verwendet
- [ ] **CALC-03**: Benutzerin sieht pro Zeitraum, wie viele Einsätze erfasst und wie viele aus Planzeiten geschätzt sind
- [ ] **CALC-04**: Einsätze ohne eigenen Träger werden dem Träger ihrer Kita zugeordnet und fallen nicht aus der Aggregation
- [ ] **CALC-05**: Freie Tage und Einsätze in der Zukunft fließen nicht in die Auswertung ein

### Visualisierung

- [ ] **CHART-01**: Benutzerin sieht die Einsätze pro Kita als absteigend sortiertes Balkenchart in der Farbe des jeweiligen Trägers, mit den Stunden je Kita als Text (Wortlaut nachgezogen gemäß D-02, Phase 3: Balkenlänge = Einsätze statt Stunden)
- [ ] **CHART-02**: Benutzerin sieht die Anzahl Einsätze pro Kita
- [ ] **CHART-03**: Benutzerin sieht die Stunden pro Träger mit Anteil am Gesamtvolumen
- [ ] **CHART-04**: Benutzerin sieht den Verlauf der Stunden pro Monat, gestapelt nach Träger
- [ ] **CHART-05**: Benutzerin sieht beim Zeigen auf ein Chart-Element dessen Detailwerte

### Tabelle & Kennzahlen

- [ ] **TAB-01**: Benutzerin sieht für den gewählten Zeitraum die Kennzahlen Total Stunden, Anzahl Einsätze, Ø Stunden pro Einsatz und Anzahl bespielter Kitas
- [ ] **TAB-02**: Benutzerin sieht eine Tabellenzeile je Träger mit Einsätzen, Stunden und Anteil
- [ ] **TAB-03**: Benutzerin klappt eine Trägerzeile auf und sieht dessen Kitas mit Einsätzen, Stunden und Ø Stunden pro Einsatz
- [ ] **TAB-04**: Benutzerin sieht je Kita und Träger die geplanten gegen die geleisteten Stunden und erkennt die Abweichung
- [ ] **TAB-05**: Benutzerin liest Tabelle und Charts auf dem Handy ohne horizontales Scrollen

### Export

- [ ] **EXP-01**: Benutzerin lädt die aggregierte Auswertung des gewählten Zeitraums als CSV herunter

## Future Requirements

Erfasst, aber nicht in v1.1.

### Auswertung

- **RPT-F01**: Dritte Aggregationsstufe Träger → Kita → Gruppe (`group_name`)
- **RPT-F02**: Druckansicht der Auswertung (`@media print`)
- **RPT-F03**: PDF-Export der Auswertung

## Out of Scope

| Feature | Reason |
|---------|--------|
| Gruppen-Ebene (`group_name`) als dritte Stufe | `group_name` ist am Einsatz oft leer — der Nutzen hängt an der Datenqualität; Träger → Kita beantwortet die gestellte Frage |
| PDF-Export der Auswertung | Bricht die Entscheidung "kein Backend-Eingriff" — Charts müssten in fpdf nachgebaut werden; der bestehende PDF-Arbeitszeitnachweis deckt den amtlichen Nachweis bereits ab |
| Druckansicht (`@media print`) | Nicht gefordert; jederzeit nachrüstbar, ohne etwas aus v1.1 umzubauen |
| Neuer Backend-Endpoint für Aggregation | `GET /api/assignments?from=&to=` liefert alles inkl. `kita`/`provider`; bei ~250 Einsätzen/Jahr ist Frontend-Aggregation ausreichend und spart Handler, Store und Tests |
| Chart-Bibliothek als Dependency | Charts werden wie `WorktimeChart.vue` als CSS/SVG gebaut — konsistent mit dem Bestand, kein Bundle-Zuwachs |
| Kosten- und Lohnauswertung | Es liegen keine Tarif- oder Lohndaten im System |
| Umbau von `WorktimeChart.vue` / `WorktimeTable.vue` | Beide sind auf Monatstage bzw. Einzeleinsätze verdrahtet; sie zu verallgemeinern wäre riskanter, als neue aggregierte Komponenten daneben zu stellen |

## Traceability

| Requirement | Phase | Status |
|-------------|-------|--------|
| NAV-01 | Phase 2 | Pending |
| NAV-02 | Phase 2 | Pending |
| FILT-01 | Phase 2 | Complete |
| FILT-02 | Phase 2 | Complete |
| FILT-03 | Phase 2 | Complete |
| FILT-04 | Phase 2 | Complete |
| FILT-05 | Phase 2 | Complete |
| FILT-06 | Phase 2 | Pending |
| CALC-01 | Phase 2 | Pending |
| CALC-02 | Phase 2 | Pending |
| CALC-03 | Phase 2 | Pending |
| CALC-04 | Phase 2 | Pending |
| CALC-05 | Phase 2 | Pending |
| CHART-01 | Phase 3 | Pending |
| CHART-02 | Phase 3 | Pending |
| CHART-03 | Phase 3 | Pending |
| CHART-04 | Phase 3 | Pending |
| CHART-05 | Phase 3 | Pending |
| TAB-01 | Phase 2 | Pending |
| TAB-02 | Phase 3 | Pending |
| TAB-03 | Phase 3 | Pending |
| TAB-04 | Phase 3 | Pending |
| TAB-05 | Phase 3 | Pending |
| EXP-01 | Phase 3 | Pending |
