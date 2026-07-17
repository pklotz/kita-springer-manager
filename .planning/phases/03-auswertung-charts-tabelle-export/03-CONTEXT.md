# Phase 3: Auswertung — Charts, Tabelle & Export - Context

**Gathered:** 2026-07-17
**Status:** Ready for planning

<domain>
## Phase Boundary

Diese Phase setzt auf der fertigen `/reports`-Seite aus Phase 2 auf und liefert das, was dort bewusst offen blieb: die visuelle Aufbereitung (drei Charts), die zweistufige Träger→Kita-Tabelle mit Plan/Ist-Vergleich, die Handy-Lesbarkeit von Tabelle und Charts sowie den CSV-Export.

Requirements: CHART-01…CHART-05, TAB-02…TAB-05, EXP-01 (10 von 24 des Milestones). Damit ist v1.1 vollständig.

**Vorhanden aus Phase 2 (nicht neu bauen):** Route `/reports`, Zeitraum- und Filter-Steuerung inkl. URL-Persistenz, `utils/hours.js` (`assignmentHours(a)` → `{ minutes, source }`), `utils/provider.js` (`effectiveProvider`), KPI-Kacheln (TAB-01), Leerzustände.

**Nicht in dieser Phase:** Gruppen-Ebene (`group_name`), PDF-Export der Auswertung, Druckansicht, Backend-Endpoint für Aggregation, Kosten-/Lohnauswertung — alle laut REQUIREMENTS.md Out of Scope, mit Begründung.

</domain>

<decisions>
## Implementation Decisions

### Chart-Set

- **D-01:** CHART-01 und CHART-02 werden **ein** Chart, nicht zwei. Begründung der Benutzerin: Einsätze sind das wichtigere Mass; Stunden und Einsätze haben sehr unterschiedliche Grössenordnungen (82.5 vs. 12), was bei zwei Balken zwei Achsen erzwingen würde; da beide Werte korrelieren, trägt ein Balken die Rangfolge und der zweite Wert kann Text sein.
- **D-02:** Im Kita-Chart bekommt **die Einsatzzahl die Balkenlänge**, die Stunden werden Text. Sortierung absteigend nach Einsätzen, Balken in Trägerfarbe (`provider.color_hex`), Beschriftung im Stil „Sonnenschein — 12 Einsätze · 82.5 h".
  **Konsequenz:** Das weicht vom Wortlaut von CHART-01 ab („Stunden pro Kita als absteigend sortiertes Balkenchart"). **REQUIREMENTS.md CHART-01 ist im Zuge dieser Phase nachzuziehen**, damit Doku und Code nicht auseinanderlaufen. Requirement-Absicht (Kita-Verteilung sichtbar machen) bleibt erfüllt, die visuelle Kodierung dreht sich um.
- **D-03:** CHART-03 (Stunden pro Träger mit Anteil) wird **ein gestapelter 100%-Balken** über die volle Breite, in Trägerfarben segmentiert, mit Legende darunter („Stiftung A — 210 h · 51%"). Der Anteil ist die Kernaussage und damit unmittelbar ablesbar; nutzt das Segment-Muster aus `WorktimeChart.vue` und braucht kaum Höhe (relevant für 320px). Kein Donut — SVG-Kreisbogen-Mathematik wäre ein neues Muster ohne Vorbild im Bestand.
- **D-04:** CHART-04 (Verlauf pro Monat, gestapelt nach Träger) wird **unter 3 Monaten Zeitraum ganz ausgeblendet**. Ein „Verlauf" aus einem Balken ist keine Aussage. Konsistent mit D-10 aus Phase 2: nichts zeigen, was garantiert nichts aussagt. Kein Umschalten auf Tagesauflösung bei kurzen Zeiträumen (zwei Aggregationsebenen + Umschaltlogik, und ~90 Tagesbalken bei 320px).
- **D-05:** Reihenfolge unter den KPI-Kacheln: **Träger-100%-Balken → Kita-Chart → Verlauf → Tabelle**. Vom Groben zum Feinen; der flache Träger-Balken liest sich als Fortsetzung der Kacheln. CSV-Button oben in der Filterleiste.

### Detailwerte & Touch

- **D-06:** CHART-05 gilt für Desktop **und** Handy: Hover am Desktop, **Tippen am Handy** öffnet denselben Tooltip; erneutes Tippen bzw. Tippen daneben schliesst ihn. Folgt dem bereits vorhandenen `@mouseenter` + `@click.stop`-Muster in `WorktimeChart.vue` — Bestandsmuster, keine Erfindung.
- **D-07:** Der Tooltip wird bei schmalen Viewports **am Rand geclamped** statt zentriert: schwebend am Element, aber Position gegen die Container-Breite begrenzt. **Constraint:** `WorktimeChart.vue` nutzt heute `max-w-[280px]` mit `-translate-x-1/2` — bei 320px Breite ragt das am Rand hinaus und verletzt TAB-05 („ohne horizontales Scrollen"). `tooltipLeft` wird dort bereits berechnet; die Begrenzung kommt dazu.

### Tabelle (TAB-02…TAB-05)

- **D-08:** TAB-04 vergleicht **Planzeit (abzüglich Pflichtpause) gegen Ist-Zeit, und zwar nur bei vollständig gebuchten Einsätzen**. Bei geschätzten Einsätzen wäre der „Ist"-Wert aus dem Plan abgeleitet — die Abweichung wäre ein Artefakt der Formel, keine Beobachtung. Geschätzte Einsätze bleiben aus dem Vergleich draussen und werden ausgewiesen.
- **D-09:** **`utils/hours.js` wird korrigiert: `hasActual` verlangt Start UND Ende** (heute genügt eine der beiden Zeiten). Ein halb gebuchter Einsatz gilt damit als geschätzt und fällt auf den Planzeit-Fallback zurück, statt als „gebucht mit 0 Minuten" zu zählen.
  **Begründung:** Das ist Befund `WR-03` aus `02-REVIEW.md`. Für die KPI-Kacheln war es ein kleiner Fehler; für TAB-04 wird es scharf — ein halb gebuchter Einsatz erzeugte sonst eine erfundene Abweichung von −100% gegen die Planzeit. **Bewusste Ausnahme:** Phase 3 fasst damit eine Phase-2-Datei an; das ist die Voraussetzung dafür, dass TAB-04 stimmt, und korrigiert die Kacheln aus Phase 2 gleich mit.
- **D-10:** **Mehrere Trägerzeilen dürfen gleichzeitig offen sein; beim Start ist alles zu.** Erst die Träger-Übersicht (TAB-02), dann gezieltes Vertiefen. Kein Akkordeon — der Vergleich zweier Träger nebeneinander ist der Zweck der Tabelle und dürfte nicht am Zuklappen scheitern.
- **D-11:** TAB-05 wird über **zwei Renderings** gelöst, exakt wie `WorktimeTable.vue`: Karten am Handy (`sm:hidden`), echte Tabelle am Desktop (`hidden sm:table`). Bestandsmuster, im Projekt bereits bei schmaler Breite erprobt. Bewusst nicht: Spalten am Handy ausblenden (TAB-04 wäre dort nicht erfüllt) und nicht horizontal scrollen (verstösst gegen den Wortlaut von TAB-05). Preis: die Zeilendarstellung existiert zweimal im Template.
- **D-12:** Die Abweichung erscheint als **Stunden + Prozent, farbcodiert nach Richtung** („82.5 h geplant · 78.0 h geleistet · −4.5 h (−5%)"). Prozent macht unterschiedlich grosse Träger vergleichbar, die absolute Zahl bleibt greifbar. Farbe nur als Verstärkung — das Vorzeichen trägt die Aussage auch ohne Farbe.

### CSV-Export (EXP-01)

- **D-13:** Die Datei enthält **genau das, was die Tabelle zeigt**: eine Zeile je Träger und je Kita, mit einer Spalte „Ebene" (Träger/Kita) zur Unterscheidung, plus Einsätze, Stunden, Anteil, Plan, Ist, Abweichung. Was man exportiert, ist was man sieht.
- **D-14:** **Die aktiven Filter ziehen mit** — exportiert wird der sichtbare Stand (Zeitraum UND Träger-/Kita-Filter). Damit die Datei später selbsterklärend bleibt, gehören Zeitraum und ein etwaiger Filter in den Dateinamen oder eine Kopfzeile.
- **D-15:** Format **Excel-freundlich**: **Semikolon** als Trennzeichen, **UTF-8 mit BOM**, **Komma als Dezimaltrennzeichen** („82,5"). Zielgruppe ist eine Person mit Excel im deutschsprachigen Raum, kein Skript: ohne BOM zeigt Excel „Sonnenschein**Ã¤**", ohne Semikolon landet alles in einer Spalte, und mit Punkt-Dezimal wird „82.5" je nach Gebietsschema als Text oder Datum interpretiert.

### Mitgenommene Review-Befunde aus Phase 2

- **D-16:** **`WR-01` und `WR-02` aus `02-REVIEW.md` werden in Phase 3 mitbehoben**, weil Phase 3 `ReportsView.vue` ohnehin anfasst und die Charts/Tabelle direkt auf diesen Filterlisten aufsetzen:
  - **WR-01** — `providersInRange`/`kitasInRange` leiten sich von `enriched` (allen geladenen Assignments inkl. zukünftiger und `status: 'free'`) statt von `consideredAll` ab und bieten dadurch Filteroptionen an, die garantiert „Keine Treffer" ergeben. Stellt **D-09 aus Phase 2** her („keine Einträge, die garantiert leer ausgehen").
  - **WR-02** — Die URL-Initialisierung validiert `from` und `to` einzeln, aber nie `from <= to`; `?from=2026-06&to=2026-01` ergibt stillschweigend einen leeren Zeitraum. Stellt **D-04 aus Phase 2** her (ungültige Range wird korrigiert), das die Selects schon erzwingen, die URL aber nicht.

### Claude's Discretion

- **Tooltip-Inhalt je Chart-Typ** — nicht im Detail diskutiert. Muster aus `WorktimeChart.vue` übernehmen (Label + farbige Segment-Zeilen mit Wert). Naheliegend: Kita-Chart → Kita + Einsätze + Stunden; Träger-Balken → Träger + Stunden + Prozent; Verlauf → Monat + Aufschlüsselung je Träger.
- **Hervorhebung des aktiven Chart-Elements** beim Hover/Tap — offen.
- **Sortierung der Träger- und Kita-Zeilen in der Tabelle**, Verhalten bei Gleichstand, etwaige Summenzeile — offen.
- **Verhalten des Kita-Charts bei sehr vielen Kitas** (Top-N mit „Rest"-Sammelposten?) — nicht diskutiert; bei ~11 Kitas im Bestand vorerst unkritisch.
- **Verhalten des 100%-Balkens bei genau einem Träger** (z.B. bei aktivem Träger-Filter) — offen.
- **Dateinamensschema und Kopfzeile der CSV**, Umgang mit leerem Ergebnis, ob die Herkunfts-Info (gebucht/geschätzt) als Spalte mitkommt — offen.
- **Achsenbeschriftung und Rundung** über die bestehenden `formatHours`/`formatHm`-Helfer aus `frontend/src/utils/time.js`.

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Planungsebene
- `.planning/ROADMAP.md` — Phase 3 Goal, Success Criteria, Depends-on (Phase 2)
- `.planning/REQUIREMENTS.md` — Wortlaut von CHART-01…05, TAB-02…05, EXP-01; **Out-of-Scope-Tabelle mit Begründungen** (Gruppen-Ebene, PDF-Export, Druckansicht, Chart-Bibliothek, Backend-Endpoint, Umbau von WorktimeChart/WorktimeTable). **CHART-01 ist gemäss D-02 nachzuziehen.**
- `.planning/PROJECT.md` — Key Decisions (Frontend-Aggregation, Planzeit-Fallback mit Pausenabzug, Herkunft ausweisen); Constraint **„Kein neues Chart-Framework: Charts werden wie `WorktimeChart.vue` als CSS/SVG in Vue gebaut — keine neue Dependency"**
- `.planning/phases/02-auswertung-grundlage-navigation-filter/02-CONTEXT.md` — D-01…D-10 der Grundlage; besonders D-03 (range-scoped Laden), D-04 (Monatsgrenzen), D-06 (Tile-Tausch bei Kita-Filter), D-07 (320px-Constraint, verweist ausdrücklich auf TAB-05), D-09 (keine leer ausgehenden Filtereinträge)
- `.planning/phases/02-auswertung-grundlage-navigation-filter/02-REVIEW.md` — **WR-01, WR-02, WR-03**; alle drei werden gemäss D-09 und D-16 in dieser Phase behoben
- `.planning/phases/02-auswertung-grundlage-navigation-filter/02-VERIFICATION.md` — was Phase 2 nachweislich liefert

### Vorbild für die Umsetzung (nicht umbauen — laut REQUIREMENTS.md Out of Scope)
- `frontend/src/components/WorktimeChart.vue` — **das zentrale Vorbild.** Gestapelte Balken ohne Chart-Bibliothek: `div` + flex, Höhe in `%`, Segmente via `flex: seg.netMin` und `backgroundColor: seg.color`; `yTicks`; Tooltip mit `@mouseenter`/`@mouseleave` **und** `@click.stop`, Position über `tooltipLeft`. CHART-04 ist im Kern dasselbe Muster auf Monate statt Tage.
- `frontend/src/components/WorktimeTable.vue` — **das Vorbild für TAB-05:** `sm:hidden` Karten fürs Handy, `hidden sm:table` fürs Desktop (Zeilen 3 und 33).

### Zu ändern
- `frontend/src/views/ReportsView.vue` — die Charts, die Tabelle und der CSV-Button kommen hier hinein (Reihenfolge gemäss D-05); ausserdem WR-01 und WR-02 (D-16)
- `frontend/src/utils/hours.js` — `hasActual` verlangt künftig Start UND Ende (D-09/WR-03)
- `.planning/REQUIREMENTS.md` — CHART-01 nachziehen (D-02)

### Referenz (nicht ändern)
- `frontend/src/utils/time.js` — `formatHours`, `formatHm`, `netWorkMinutes`, `diffMinutes`, `grossWorkMinutes`, `requiredBreakMinutes`; **`formatHours(0)` liefert `''`, nicht `'0'`** — bei Abweichungen und Leerwerten relevant
- `frontend/src/utils/provider.js` — `effectiveProvider(a, kitas, providers)` aus Phase 2; die Träger-Zuordnung aller Charts und der Tabelle läuft darüber (CALC-04)
- `frontend/src/api/index.js` — `blobDownload()` (Zeile ~175): der Download-Auslöser (`URL.createObjectURL` + `a.download` + `revokeObjectURL`) ist wiederverwendbar; der `api.get(..., responseType: 'blob')`-Teil **nicht**, weil die CSV im Frontend entsteht und nicht vom Server kommt
- `.planning/codebase/CONVENTIONS.md`, `.planning/codebase/STRUCTURE.md` — Projektkonventionen
- `CLAUDE.md` — Frontend-Konventionen (Tailwind inline, dayjs, deutsche UI-Strings, Theme `#2563eb`)

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- **`WorktimeChart.vue` (235 Zeilen)** — beweist, dass gestapelte Balken pro Träger ohne Bibliothek bereits gelöst sind: `div`-basiert mit flex und Prozenthöhen, Segmentfarbe aus `provider.color_hex`, Tooltip mit Farbpunkt je Segment. CHART-04 kann sich daran eng anlehnen; CHART-03 nutzt dasselbe Segment-Prinzip auf einem einzelnen 100%-Balken.
- **`WorktimeTable.vue` (124 Zeilen)** — das Zwei-Rendering-Muster für TAB-05 ist im Bestand vorhanden und erprobt.
- **`provider.color_hex`** — durchgängiges Farbschema; verbindet Kita-Chart, Träger-Balken, Verlauf und Tabelle visuell.
- **`assignmentHours(a)` aus Phase 2** — liefert `{ minutes, source }`; `source` (`booked`/`estimated`) ist die Grundlage für D-08 (nur gebuchte in den Plan/Ist-Vergleich). Nach D-09 wird `hasActual` dort verschärft.
- **`blobDownload()`** — der Download-Trigger ist wiederverwendbar, die Server-Fetch-Hälfte nicht.

### Established Patterns
- Aggregation ausschliesslich clientseitig in `computed`-Properties; kein Aggregations-Endpoint, und es soll keinen geben (~250 Einsätze/Jahr).
- Filter- und Navigationszustand lebt in URL-Query-Params, nicht in Pinia.
- Tailwind-Utilities inline; keine eigene CSS-Datei.
- Monats-Keys entstehen per `date.slice(0, 7)` aus dem `YYYY-MM-DD`-Format des Backends — direkt nutzbar für CHART-04.
- Views laden Daten selbst via `Promise.all([assignmentsApi.list(from, to), providersApi.list(), kitasApi.list()])`.

### Integration Points
- `ReportsView.vue` — die Charts und die Tabelle setzen auf den bestehenden `considered`/`consideredAll`-Computeds und der Filterleiste aus Phase 2 auf. Nach D-16 werden `providersInRange`/`kitasInRange` dabei auf `consideredAll` umgestellt.
- Neue Komponenten entstehen **neben** `WorktimeChart.vue`/`WorktimeTable.vue` in `frontend/src/components/`, nicht durch deren Verallgemeinerung.

### Fallstricke aus dem Bestand
- **`formatHours(0)` liefert `''`, nicht `'0'`** — bei einer Abweichung von exakt 0 h und bei Kitas ohne Planzeiten relevant.
- **Der Tooltip aus `WorktimeChart.vue` ist auf 320px zu breit** (`max-w-[280px]` + `-translate-x-1/2`) — D-07 adressiert genau das; ungeprüft übernommen bräche es TAB-05.
- **`a.provider_id` ist bei manuellen Einsätzen leer** — die Träger-Zuordnung muss überall über `effectiveProvider` laufen (CALC-04), auch in Charts und Tabelle.
- **`diffMinutes` behandelt `end < start` als Übernacht-Schicht (+24 h)** — beim Planzeit-Fallback nicht wegoptimieren.
- **`HistoryView.vue` filtert stur auf `a.provider_id`** und wird weiterhin nicht angefasst (siehe Deferred).

</code_context>

<specifics>
## Specific Ideas

- Das Kita-Chart wurde anhand der Skalen-Frage entschieden: Stunden (~82.5) und Einsätze (~12) sind zu verschieden für zwei Balken auf einer Achse, aber korreliert — deshalb ein Chart, Balken = Einsätze, Stunden als Text: „Sonnenschein — 12 Einsätze · 82.5 h".
- Der Träger-Anteil wurde als einzelner, voll breiter 100%-Balken mit Legende darunter festgelegt: „Stiftung A — 210 h · 51%".
- Die Abweichung wurde im Format „82.5 h geplant · 78.0 h geleistet · −4.5 h (−5%)" entschieden, Farbe nur als Verstärkung des Vorzeichens.
- Der Auslöser für D-09 war ein konkreter Fall: ein Einsatz mit nur erfasster Startzeit gilt heute als „gebucht mit 0 Minuten" und erzeugte in TAB-04 eine erfundene Abweichung von −100%.
- Ausgangspunkt der Diskussion war die Beobachtung der Benutzerin, dass auf `/reports` nur die KPI-Kacheln erscheinen und keine Charts — korrekt, da die Charts erst diese Phase liefert.

</specifics>

<deferred>
## Deferred Ideas

- **Träger-Filter-Bug in `HistoryView.vue`** — die Historie lässt Einsätze ohne eigenen `provider_id` aus dem Träger-Filter fallen (in der Auswertung durch CALC-04 gelöst). Aus Phase 2 übernommen, weiterhin ein eigener kleiner Fix ausserhalb der Auswertung.
- **Toggle „nur gebuchte Einsätze zeigen"** — aus Phase 2 übernommen; wäre eine neue Filter-Fähigkeit über FILT-01…06 hinaus. Nicht in v1.1.
- **Umschalten des Verlaufs auf Tagesauflösung bei kurzen Zeiträumen** — bei D-04 verworfen (zwei Aggregationsebenen + Umschaltlogik; ~90 Tagesbalken bei 320px). Nachrüstbar, falls sich das Ausblenden als zu stumpf erweist.
- **Top-N-Begrenzung des Kita-Charts mit „Rest"-Sammelposten** — bei ~11 Kitas unnötig; relevant, falls die Kita-Zahl deutlich wächst.
- **Klick auf ein Chart-Element setzt den Filter** — durch D-06 implizit ausgeschlossen (der Tap ist mit dem Tooltip belegt) und wäre eine neue Fähigkeit über FILT-03/04 hinaus.

</deferred>

---

*Phase: 3-Auswertung — Charts, Tabelle & Export*
*Context gathered: 2026-07-17*
