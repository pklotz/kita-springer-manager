# Phase 2: Auswertung — Grundlage, Navigation & Filter - Context

**Gathered:** 2026-07-16
**Status:** Ready for planning

<domain>
## Phase Boundary

Diese Phase liefert die `/reports`-Seite selbst: den Einstieg (Button neben "Historie", Route), die Zeitraum- und Filter-Steuerung, die Rechengrundlage (`utils/hours.js`, `utils/provider.js`) und als sichtbares Ergebnis die Kennzahlen-Kopfzeile plus Leerzustand.

Requirements: NAV-01, NAV-02, FILT-01…FILT-06, CALC-01…CALC-05, TAB-01 (14 von 24 des Milestones).

**Nicht in dieser Phase:** Charts (CHART-01…05), zweistufige Träger→Kita-Tabelle (TAB-02…04), Mobile-Lesbarkeit der Tabelle (TAB-05), CSV-Export (EXP-01) — alles Phase 3. Am Ende von Phase 2 steht eine echte, filterbare Seite mit korrekten Zahlen, aber ohne Visualisierung.

</domain>

<decisions>
## Implementation Decisions

### Zeitraum-Steuerung

- **D-01:** Preset-Chips (Dieses Jahr / Letzte 12 Monate / Letztes Jahr) **plus** zwei Monats-Selects (Von/Bis) nebeneinander sichtbar — kein Aufklapp-Mechanismus. Ein Chip-Klick setzt beide Selects mit. Ändert die Benutzerin einen Select von Hand, wird kein Chip mehr hervorgehoben (Zustand "benutzerdefiniert").
- **D-02:** Default ohne URL-Parameter ist **Dieses Jahr** (Kalenderjahr ab Januar). Bewusst gewählt trotz des Hinweises, dass die Ansicht im Januar dünn wird — D-09 fängt das ab.
- **D-03:** Daten werden **passend zur Range nachgeladen**: `assignmentsApi.list(from, to)` mit exakt den Range-Grenzen bei jeder Änderung. Kein pauschales 2-Jahres-Fenster wie heute in `HistoryView.vue` und `WorktimeView.vue` — was angezeigt wird, wurde auch geladen.
- **D-04:** Monatsgrenzen der Selects und ungültige Ranges (Bis vor Von) sind nicht ausdiskutiert. Naheliegendes Muster: Auswahl vom ersten erfassten Einsatz bis zum aktuellen Monat, ungültige Range wird automatisch korrigiert.

### Kennzahlen (TAB-01)

- **D-05:** Vier Tiles: Total Stunden, Anzahl Einsätze, Ø Stunden pro Einsatz, Anzahl bespielter Kitas.
- **D-06:** Bei aktivem Kita-Filter wird das Kitas-Tile (zeigte sonst zwangsläufig "1") durch **Anteil am Gesamtvolumen** ersetzt — diese Kita gegen alles im Zeitraum. Die Kopfzeile bleibt in jedem Zustand vierspaltig.
- **D-07:** Auf dem Handy bleiben die vier Tiles in **einer Reihe**, kleiner skaliert. **Constraint:** Die Tiles müssen schrumpfen, nicht überlaufen — bei 320 px Breite verifizieren, sonst Konflikt mit TAB-05.

### Filter-Verhalten & Leerzustand

- **D-08:** Kaskade in beiden Richtungen: Kita wählen → Träger-Filter stellt sich automatisch auf den Träger dieser Kita. Träger wechseln → Kita-Filter geht auf "Alle Kitas" zurück (eine Kita gehört genau einem Träger; ohne Reset wäre der Träger-Filter unbedienbar, weil er auf den Träger der gehaltenen Kita zurückspringen würde).
- **D-09:** Das Kita-Dropdown bietet **nur Kitas mit Einsätzen im gewählten Zeitraum** an — Muster von `kitasInHistory` in `HistoryView.vue`. Die Liste ändert sich mit dem Zeitraum; keine Einträge, die garantiert leer ausgehen.
- **D-10:** Leerzustand unterscheidet zwei Fälle **mit Ausweg**:
  - Ohne aktive Filter: "Keine Einsätze in diesem Zeitraum" plus Hinweis auf den nächsten Zeitraum mit Daten — fängt den Januar-Fall des "Dieses Jahr"-Defaults (D-02) ab.
  - Mit aktiven Filtern: "Keine Treffer für diese Filter" plus Link zum Zurücksetzen.

### Claude's Discretion

- **Herkunfts-Ausweis (CALC-03)** — nicht diskutiert, Entscheidung liegt bei Claude. Festgelegt: eine **dezente Zeile unter der Kennzahlen-Kopfzeile**, z.B. "54 von 58 Einsätzen gebucht · 4 aus Planzeiten geschätzt", die nur erscheint, wenn geschätzte Einsätze im Zeitraum liegen. Kein Warnbanner (fehlende Buchungen sind ein normaler Zustand, kein Fehler — ein Banner würde abstumpfen) und keine Badges an den einzelnen Tiles (zu unruhig für vier Kacheln). Die Zeile ist der Ort, an dem die Auswertung zugibt, dass sie an dieser Stelle schätzt.
- **Button-Beschriftung und Icon** neben "Historie" — nicht diskutiert. Naheliegend: Label "Auswertung", Icon aus `lucide-vue-next` passend zum Bestand (`CalendarView.vue` nutzt dort bereits das etablierte Muster).
- **Beschriftung und Rundung der Kennzahlen** über die bestehenden `formatHours`/`formatHm`-Helfer in `frontend/src/utils/time.js`.
- **Ladezustand beim Range-Wechsel** (D-03 erzeugt einen Request pro Änderung) — Ausgestaltung offen.

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Planungsebene
- `.planning/ROADMAP.md` — Phase 2 Goal, Success Criteria, Canonical refs; Phase 3 zur Abgrenzung
- `.planning/REQUIREMENTS.md` — Wortlaut von NAV-01…02, FILT-01…06, CALC-01…05, TAB-01; Out-of-Scope-Tabelle mit Begründungen
- `.planning/PROJECT.md` — Key Decisions (Frontend-Aggregation, Planzeit-Fallback mit Pausenabzug, Herkunft ausweisen), Constraints (kein Backend-Eingriff, keine Chart-Bibliothek)

### Neu anzulegen
- `frontend/src/views/ReportsView.vue` — die View: Filterleiste, Kennzahlen, Leerzustand; Grundgerüst, auf dem Phase 3 aufsetzt
- `frontend/src/utils/hours.js` — Stunden pro Einsatz: Ist-Zeiten, sonst Planzeiten abzüglich Pflichtpause, mit Herkunfts-Flag (gebucht/geschätzt)
- `frontend/src/utils/provider.js` — `effectiveProvider()`, extrahiert aus `frontend/src/views/WorktimeView.vue`

### Zu ändern
- `frontend/src/router/index.js` — neue Route `/reports` (Muster: alle Routen sind lazy `() => import(...)`)
- `frontend/src/views/CalendarView.vue` — Button neben dem bestehenden `/history`-RouterLink (Zeile ~16)
- `frontend/src/views/WorktimeView.vue` — `effectiveProvider` wird durch den Import aus `utils/provider.js` ersetzt; Verhalten muss identisch bleiben

### Vorbild und Referenz (nicht ändern)
- `frontend/src/utils/time.js` — `diffMinutes`, `netWorkMinutes`, `grossWorkMinutes`, `requiredBreakMinutes`, `formatHours`, `formatHm`; die Rechengrundlage von `hours.js` baut ausschließlich darauf auf
- `frontend/src/views/HistoryView.vue` — Muster für Filter + URL-Sync (`router.replace` in einem `watch`) und für `kitasInHistory`/`providersInHistory` (Filterlisten aus den Daten ableiten)
- `frontend/src/views/WorktimeView.vue` — Quelle von `effectiveProvider`; zeigt auch das Muster "Assignments mit effektivem Provider anreichern, dann filtern/gruppieren"
- `frontend/src/api/index.js` — `assignmentsApi.list(from, to)`; kein neuer API-Aufruf nötig
- `.planning/codebase/CONVENTIONS.md`, `.planning/codebase/STRUCTURE.md` — Projektkonventionen
- `CLAUDE.md` — Frontend-Konventionen (Tailwind inline, dayjs, `utils/time.js`, Theme-Farbe `#2563eb`)

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `utils/time.js`: deckt die gesamte Stundenarithmetik ab. `netWorkMinutes(start, break, end)` für den Ist-Fall, `diffMinutes(start, end)` minus `requiredBreakMinutes(grossWorkMinutes(...), provider.min_break_minutes)` für den Plan-Fallback. `hours.js` ist ein dünner Wrapper darüber, keine neue Arithmetik.
- `HistoryView.vue`: Filter-plus-URL-Sync-Muster (`watch([...], () => router.replace({ query: {...} }))`) und das Ableiten der Filterlisten aus den geladenen Daten (`kitasInHistory`, `providersInHistory`).
- `WorktimeView.vue`: `effectiveProvider(a)` — löst `a.provider_id`, sonst `kitas.find(k => k.id === a.kita_id)?.provider_id`, dann Lookup in `providers`. Wird nach `utils/provider.js` gezogen und von beiden Views genutzt.
- `provider.color_hex`: durchgängiges Farbschema, in Phase 3 für die Charts zentral.

### Established Patterns
- Views laden ihre Daten selbst in `onMounted` via `Promise.all([assignmentsApi.list(...), providersApi.list(), kitasApi.list()])` — die Auswertung braucht alle drei, weil der Provider-Fallback die Kita-Liste voraussetzt.
- Aggregation passiert clientseitig in `computed`-Properties; es gibt keinen Aggregations-Endpoint und soll keinen geben.
- Filter- und Navigationszustand lebt in URL-Query-Params, nicht in Pinia.
- Tailwind-Utilities inline; keine eigene CSS-Datei.
- Backend-Datumsformat: `YYYY-MM-DD` (TEXT), Zeiten `HH:MM`. Monats-Keys entstehen per `date.slice(0, 7)`.

### Integration Points
- `router/index.js` — Route `/reports`, lazy import wie alle anderen.
- `CalendarView.vue` Zeile ~16 — der bestehende `<RouterLink to="/history">` ist der Anker für den neuen Button.
- `WorktimeView.vue` — einziger bestehender Aufrufer von `effectiveProvider`; muss beim Extrahieren mitgezogen werden, ohne sein Verhalten zu ändern.

### Fallstricke aus dem Bestand
- `a.provider_id` ist bei manuellen Einsätzen leer. `HistoryView.vue` filtert heute stur auf `a.provider_id` und lässt manuelle Einsätze aus dem Träger-Filter fallen — CALC-04 verlangt für die Auswertung ausdrücklich den Kita-Fallback. **`HistoryView.vue` wird in dieser Phase nicht angefasst**; sein Verhalten ist ein eigenes Thema.
- `formatHours(0)` liefert `''`, nicht `'0'` — bei Kennzahlen und Leerzuständen relevant.
- `diffMinutes` behandelt `end < start` als Übernacht-Schicht (+24 h); für Planzeiten der Kita-Einsätze unkritisch, aber beim Fallback nicht wegoptimieren.

</code_context>

<specifics>
## Specific Ideas

- Die Zeitraum-Steuerung wurde anhand eines konkreten Layouts entschieden: Chips in einer Zeile, darunter "Von [Monat ▾] Bis [Monat ▾]". Aktiver Chip hervorgehoben; manuelle Select-Änderung hebt die Hervorhebung auf.
- Die Kaskade wurde anhand durchgespielter Abläufe festgelegt (Kita "Sonnenschein" → Träger zieht auf "Stiftung A" nach; Trägerwechsel auf "Stadt Bern" → Kita zurück auf "Alle").
- Die Kennzahlen-Kopfzeile wurde als vierspaltige Tile-Reihe entschieden: `412.5 h Stunden | 58 Einsätze | 7.1 h Ø/Eins. | 11 Kitas`.

</specifics>

<deferred>
## Deferred Ideas

- **Träger-Filter-Bug in `HistoryView.vue`** — die Historie lässt Einsätze ohne eigenen `provider_id` aus dem Träger-Filter fallen. In der Auswertung durch CALC-04 gelöst; in der Historie bleibt es bestehen. Eigener kleiner Fix, gehört nicht in diese Phase.
- **Toggle "nur gebuchte Einsätze zeigen"** — kam bei der Herkunfts-Frage als Möglichkeit auf, wäre aber eine neue Filter-Fähigkeit über FILT-01…06 hinaus. Nicht in v1.1.

</deferred>

---

*Phase: 2-Auswertung — Grundlage, Navigation & Filter*
*Context gathered: 2026-07-16*
