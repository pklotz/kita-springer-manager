# Phase 3: Auswertung — Charts, Tabelle & Export - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-07-17
**Phase:** 3-Auswertung — Charts, Tabelle & Export
**Areas discussed:** Chart-Set & Anordnung, Detailwerte & Touch, Tabelle: Aufklappen & Plan/Ist, CSV-Inhalt & -Format

---

## Chart-Set & Anordnung

### Frage 1 — CHART-01 und CHART-02: ein Chart oder zwei?

| Option | Description | Selected |
|--------|-------------|----------|
| Ein Chart, Einsätze als Sekundärwert | Balkenchart nach Stunden, Einsatzzahl als dezente Beschriftung | (im Kern gewählt, aber umgedreht — siehe Frage 2) |
| Zwei getrennte Charts | Zwei Balkencharts untereinander; doppelte Höhe, divergierende Sortierung | |
| Ein Chart, Einsätze nur im Detail | Balken nur nach Stunden; Einsätze nur beim Antippen | |

**User's choice:** Freitext — „Einsätze sind wichtiger als Stunden, schwierig weil Anzahl Einsätze und Stunden sehr unterschiedliche Zahlen sind, daher bräuchte man 2 achsen, sonst funktioniert das nicht. Beide werte sind aber korrelliert und daher 1 chart."
**Notes:** Die Antwort deckte einen Konflikt mit dem Wortlaut von CHART-01 auf („Stunden … als absteigend sortiertes Balkenchart"). Claude wies darauf hin, dass eine zweite Achse nur nötig wäre, wenn beide Werte als Balken verglichen werden — da sie korrelieren, trägt ein Balken die Rangfolge und der zweite Wert kann Text sein. Daraus folgte Frage 2.

### Frage 2 — Welcher Wert bekommt die Balkenlänge?

| Option | Description | Selected |
|--------|-------------|----------|
| Balken = Einsätze, Stunden als Text | Folgt der Priorität des Users; weicht von CHART-01 ab, REQUIREMENTS.md wird nachgezogen | ✓ |
| Balken = Stunden, Einsätze prominent als Text | Hält CHART-01 wörtlich ein; Reihenfolge wegen Korrelation ohnehin ähnlich | |
| Balken = Stunden, unterteilt in Einsatz-Segmente | Beide Werte visuell, eine Achse; Risiko schmaler Segmente bei 30+ Einsätzen und 320px | |

**User's choice:** Balken = Einsätze, Stunden als Text
**Notes:** Bewusste Requirement-Abweichung. REQUIREMENTS.md CHART-01 wird in Phase 3 nachgezogen, damit Doku und Code nicht auseinanderlaufen (→ D-02).

### Frage 3 — Darstellung von CHART-03 (Stunden pro Träger mit Anteil)

| Option | Description | Selected |
|--------|-------------|----------|
| Ein gestapelter 100%-Balken | Voll breit, in Trägerfarben segmentiert, Legende darunter; nutzt WorktimeChart-Segmentmuster, wenig Höhe | ✓ |
| Donut mit Legende | Klassisch für Anteile, aber SVG-Kreisbogen-Mathematik ohne Vorbild im Bestand; viel Fläche bei 320px | |
| Balkenchart je Träger + Prozent-Label | Konsistent zum Kita-Chart, aber Anteil nur abgelesen; bei 2–3 Trägern leer wirkend | |

**User's choice:** Ein gestapelter 100%-Balken
**Notes:** —

### Frage 4 — Verlaufs-Chart (CHART-04) bei kurzem Zeitraum

| Option | Description | Selected |
|--------|-------------|----------|
| Chart ausblenden unter 3 Monaten | „Verlauf" aus einem Balken ist keine Aussage; konsistent mit D-10 aus Phase 2 | ✓ |
| Immer zeigen, auch mit einem Balken | Kein Layout-Springen, aber einzelner Balken wirkt defekt | |
| Bei kurzem Zeitraum auf Tage umstellen | Verlauf bliebe aussagekräftig, aber zwei Aggregationsebenen + ~90 Balken bei 320px | |

**User's choice:** Chart ausblenden unter 3 Monaten
**Notes:** Die Frage entstand direkt aus der Beobachtung des Users, dass er den Zeitraum auf einen Monat eingeschränkt hatte.

### Frage 5 — Reihenfolge der Blöcke

| Option | Description | Selected |
|--------|-------------|----------|
| Träger-Balken → Kita-Chart → Verlauf → Tabelle | Vom Groben zum Feinen; flacher Träger-Balken als Fortsetzung der Kacheln | ✓ |
| Kita-Chart → Träger-Balken → Verlauf → Tabelle | Kitas zuerst, aber grösstes Chart direkt unter den Kacheln — langes Scrollen am Handy | |
| Verlauf → Träger-Balken → Kita-Chart → Tabelle | Entwicklung zuerst, kollidiert aber mit dem Ausblenden unter 3 Monaten | |

**User's choice:** Träger-Balken → Kita-Chart → Verlauf → Tabelle
**Notes:** CSV-Button oben in der Filterleiste.

---

## Detailwerte & Touch

### Frage 1 — Detailwerte am Handy (CHART-05)

| Option | Description | Selected |
|--------|-------------|----------|
| Tippen zeigt Tooltip, erneut tippen schliesst | Desktop Hover, Handy Tap; folgt dem vorhandenen @mouseenter + @click-Muster in WorktimeChart.vue | ✓ |
| Werte immer sichtbar, kein Tooltip | Funktioniert überall gleich, aber gestapelter Verlauf hat je Segment mehrere Werte — passt nicht bei 320px | |
| Tooltip nur am Desktop, Handy nutzt die Tabelle | Wenigster Aufwand, aber CHART-05 am Handy effektiv nicht erfüllt | |

**User's choice:** Tippen zeigt Tooltip, erneut tippen schliesst
**Notes:** —

### Frage 2 — Tooltip-Verhalten bei 320px

| Option | Description | Selected |
|--------|-------------|----------|
| Am Rand anstossen lassen (clamped) | Schwebend am Element, Position gegen Container-Breite begrenzt; tooltipLeft wird bereits berechnet | ✓ |
| Am Handy fest unter dem Chart andocken | Kann nie überlaufen, aber loserer Bezug zum angetippten Balken | |
| Tooltip schmaler machen (unter 160px) | Einfach, aber gestapelter Verlauf bricht um oder wird abgeschnitten | |

**User's choice:** Am Rand anstossen lassen (clamped)
**Notes:** Claude wies darauf hin, dass WorktimeChart.vue heute `max-w-[280px]` + `-translate-x-1/2` nutzt — bei 320px ragt das am Rand hinaus und verletzt TAB-05 („ohne horizontales Scrollen").

---

## Tabelle: Aufklappen & Plan/Ist

### Frage 1 — Was vergleicht TAB-04?

| Option | Description | Selected |
|--------|-------------|----------|
| Planzeit vs. Ist-Zeit, nur bei gebuchten Einsätzen | Abweichung nur dort ehrlich, wo beides vorliegt; geschätzte bleiben draussen | ✓ |
| Planzeit vs. assignmentHours(), alle Einsätze | Vollständiger, aber bei geschätzten wäre die Abweichung ein Formel-Artefakt | |
| Nur Abweichung anzeigen, ohne Plan/Ist-Spalten | Spart Breite, erfüllt aber den Wortlaut von TAB-04 nicht | |

**User's choice:** Planzeit vs. Ist-Zeit, nur bei gebuchten Einsätzen
**Notes:** —

### Frage 2 — Halb gebuchte Einsätze (Review-Befund WR-03)

| Option | Description | Selected |
|--------|-------------|----------|
| hours.js korrigieren: nur vollständig = gebucht | Behebt WR-03 an der Wurzel, korrigiert die KPI-Kacheln aus Phase 2 mit; berührt eine Phase-2-Datei | ✓ |
| In TAB-04 gesondert ausschliessen | Lässt Phase 2 unberührt, aber „was gilt als gebucht?" existiert dann an zwei Orten mit zwei Antworten | |
| Ignorieren — kommt in der Praxis nicht vor | Spart Aufwand; laut Review erzwingt aber weder Formular noch Validator beide Zeiten | |

**User's choice:** hours.js korrigieren: nur vollständig = gebucht
**Notes:** Claude brachte den offenen Befund WR-03 aus 02-REVIEW.md ein: `hasActual` ist heute true, sobald eine der beiden Ist-Zeiten gesetzt ist — ein halb gebuchter Einsatz gälte als „gebucht mit 0 Minuten" und erzeugte in TAB-04 eine erfundene Abweichung von −100%. Bewusste Ausnahme von der Phasengrenze.

### Frage 3 — Aufklapp-Verhalten (TAB-02/TAB-03)

| Option | Description | Selected |
|--------|-------------|----------|
| Mehrere gleichzeitig offen, alle zu beim Start | Erlaubt Trägervergleich nebeneinander; erst TAB-02-Übersicht, dann vertiefen | ✓ |
| Akkordeon — immer nur eine Zeile offen | Hält die Tabelle kurz, aber Vergleich nur über Hin- und Herklicken | |
| Alles offen beim Start | Kein Klick nötig, aber TAB-02 geht unter und langes Scrollen am Handy | |

**User's choice:** Mehrere gleichzeitig offen, alle zu beim Start
**Notes:** —

### Frage 4 — Handy-Lesbarkeit der Tabelle (TAB-05)

| Option | Description | Selected |
|--------|-------------|----------|
| Zwei Renderings wie WorktimeTable.vue | Karten am Handy (sm:hidden), Tabelle am Desktop (hidden sm:table); erprobtes Bestandsmuster | ✓ |
| Eine Tabelle, Spalten am Handy reduzieren | Nur ein Template, aber TAB-04 wäre am Handy nicht erfüllt | |
| Eine Tabelle, horizontal scrollbar | Einfachste Lösung, verstösst aber direkt gegen den Wortlaut von TAB-05 | |

**User's choice:** Zwei Renderings wie WorktimeTable.vue
**Notes:** Preis: Zeilendarstellung existiert zweimal im Template und muss doppelt gepflegt werden.

### Frage 5 — Darstellung der Abweichung

| Option | Description | Selected |
|--------|-------------|----------|
| Stunden + Prozent, farbcodiert nach Richtung | Prozent macht Träger vergleichbar, absolute Zahl bleibt greifbar; Farbe nur Verstärkung | ✓ |
| Nur absolute Stunden, farbcodiert | Am schmalsten, aber ohne Prozent fehlt der Maßstab | |
| Zahl plus kleiner Abweichungsbalken | Auf einen Blick erfassbar, aber mehr Breite in einer Zeile mit sechs Werten | |

**User's choice:** Stunden + Prozent, farbcodiert nach Richtung
**Notes:** —

---

## CSV-Inhalt & -Format

### Frage 1 — Aggregationsebene

| Option | Description | Selected |
|--------|-------------|----------|
| Genau die Tabelle: Träger- und Kita-Zeilen | Mit Ebenen-Spalte; was man exportiert ist was man sieht | ✓ |
| Nur Kita-Zeilen (flach) | Ideal für Pivot, aber weicht vom Bildschirm ab und Träger-Summen fehlen | |
| Nur Träger-Zeilen | Kompakteste Zusammenfassung, aber Kita-Details gehen verloren | |

**User's choice:** Genau die Tabelle: Träger- und Kita-Zeilen
**Notes:** EXP-01 sagt „aggregierte Auswertung" — ein Roh-Export einzelner Einsätze war damit von vornherein ausgeschlossen.

### Frage 2 — Ziehen die Filter mit?

| Option | Description | Selected |
|--------|-------------|----------|
| Ja — exportiert wird, was gerade sichtbar ist | „Was ich sehe, bekomme ich"; Zeitraum/Filter gehören in Dateiname oder Kopfzeile | ✓ |
| Nur der Zeitraum, Filter werden ignoriert | Vollständiger Datensatz, aber Bildschirm und Datei zeigen Unterschiedliches | |

**User's choice:** Ja — exportiert wird, was gerade sichtbar ist
**Notes:** —

### Frage 3 — Format

| Option | Description | Selected |
|--------|-------------|----------|
| Excel-freundlich: Semikolon, UTF-8 mit BOM, Komma-Dezimal | Öffnet im deutschsprachigen Raum per Doppelklick korrekt in Spalten mit Umlauten | ✓ |
| Standard-CSV: Komma, UTF-8 ohne BOM, Punkt-Dezimal | RFC-4180-konform für Skripte, aber deutsches Excel zeigt eine Spalte und „Sonnenschein**Ã¤**" | |
| Semikolon + BOM, aber Punkt-Dezimal | Mischform; „82.5" wird je nach Gebietsschema als Text oder Datum interpretiert | |

**User's choice:** Excel-freundlich: Semikolon, UTF-8 mit BOM, Komma-Dezimal
**Notes:** Zielgruppe ist eine Person mit Excel, kein Skript.

---

## Abschlussfrage — Offene Review-Befunde aus Phase 2

| Option | Description | Selected |
|--------|-------------|----------|
| Ja, beide in Phase 3 mitnehmen | ReportsView.vue wird ohnehin angefasst; stellt D-09 bzw. D-04 aus Phase 2 her | ✓ |
| Nein, separat als Quick-Task | Sauberere Phasengrenze, aber Phase 3 baut zwischenzeitlich auf bekanntem Fehlverhalten auf | |
| Nur WR-01, WR-02 später | WR-01 berührt die Filterlisten direkt; WR-02 trifft nur manuell gebastelte Links | |

**User's choice:** Ja, beide in Phase 3 mitnehmen
**Notes:** Claude hatte nach Phase 2 empfohlen, WR-01/WR-02 vor Phase 3 zu entscheiden. WR-03 war bereits über TAB-04 miterledigt worden; damit werden alle drei Review-Befunde in Phase 3 behoben (→ D-16).

---

## Claude's Discretion

- Tooltip-Inhalt je Chart-Typ (Muster aus WorktimeChart.vue übernehmen)
- Hervorhebung des aktiven Chart-Elements beim Hover/Tap
- Sortierung der Träger- und Kita-Zeilen in der Tabelle, Verhalten bei Gleichstand, etwaige Summenzeile
- Verhalten des Kita-Charts bei sehr vielen Kitas (Top-N mit „Rest"?)
- Verhalten des 100%-Balkens bei genau einem Träger
- Dateinamensschema und Kopfzeile der CSV, Umgang mit leerem Ergebnis, Herkunfts-Info als Spalte?
- Achsenbeschriftung und Rundung über die bestehenden formatHours/formatHm-Helfer

## Deferred Ideas

- Träger-Filter-Bug in `HistoryView.vue` (aus Phase 2 übernommen)
- Toggle „nur gebuchte Einsätze zeigen" (aus Phase 2 übernommen)
- Umschalten des Verlaufs auf Tagesauflösung bei kurzen Zeiträumen (bei D-04 verworfen)
- Top-N-Begrenzung des Kita-Charts mit „Rest"-Sammelposten
- Klick auf ein Chart-Element setzt den Filter (durch D-06 implizit ausgeschlossen)
