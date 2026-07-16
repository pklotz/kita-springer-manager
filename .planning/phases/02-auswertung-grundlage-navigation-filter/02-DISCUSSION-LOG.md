# Phase 2: Auswertung — Grundlage, Navigation & Filter - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-07-16
**Phase:** 2-auswertung-grundlage-navigation-filter
**Areas discussed:** Zeitraum-Steuerung, Kennzahlen-Zuschnitt, Filter-Verhalten & Leerzustand
**Areas offered but not selected:** Herkunfts-Ausweis (→ Claude's Discretion)

---

## Zeitraum-Steuerung

### Aussehen der Steuerung

| Option | Description | Selected |
|--------|-------------|----------|
| Presets + Monats-Selects | Preset-Chips für den Normalfall, daneben zwei Monats-Selects fürs Feintuning | ✓ |
| Preset-Dropdown mit 'Benutzerdefiniert' | Einzelnes Dropdown, Selects erscheinen erst bei Bedarf; kompakter, aber Layout springt | |
| Nur zwei Monats-Selects | Ohne Presets, am nächsten am Bestand; FILT-02 müsste aus der Phase fallen | |

**User's choice:** Presets + Monats-Selects (Empfehlung)
**Notes:** Anhand eines ASCII-Layouts entschieden. Aktiver Chip hervorgehoben; manuelle Select-Änderung hebt die Hervorhebung auf (= benutzerdefiniert).

### Default-Zeitraum

| Option | Description | Selected |
|--------|-------------|----------|
| Letzte 12 Monate | Immer ein voller Jahreszyklus, zu jeder Jahreszeit aussagekräftig (Empfehlung) | |
| Dieses Jahr | Kalenderjahr ab Januar; vertraut aus der Abrechnungslogik, am Jahresanfang dünn | ✓ |
| Alle Daten | Vom ersten Einsatz bis heute; macht den Monatsverlauf in Phase 3 unübersichtlich | |

**User's choice:** Dieses Jahr — gegen die Empfehlung
**Notes:** Der Januar-Fall (Ansicht fast leer, obwohl Daten da sind) wurde vor der Wahl benannt und danach erneut aufgegriffen. Der Leerzustand fängt ihn ab (D-10): ohne aktive Filter erscheint ein Hinweis auf den nächsten Zeitraum mit Daten.

### Datenladen

| Option | Description | Selected |
|--------|-------------|----------|
| Passend zur Range nachladen | `assignmentsApi.list(from, to)` mit exakten Grenzen pro Änderung; korrekt für beliebige Zeiträume (Empfehlung) | ✓ |
| Einmal breit laden, clientseitig filtern | Flüssiger, aber schweigend falsch vor dem Ladefenster — der Fehler, den HistoryView/WorktimeView heute haben | |
| Du entscheidest | Claude wählt beim Planen | |

**User's choice:** Passend zur Range nachladen (Empfehlung)
**Notes:** —

### Nicht vertieft

Monatsgrenzen der Selects und Bis-vor-Von-Verhalten: bewusst offen gelassen, naheliegendes Muster in CONTEXT.md D-04 festgehalten.

---

## Kennzahlen-Zuschnitt

### Auswahl der Kennzahlen

| Option | Description | Selected |
|--------|-------------|----------|
| Stunden / Einsätze / Ø h / Kitas | Wie in TAB-01 formuliert (Empfehlung) | ✓ |
| Stunden / Einsätze / Ø h / Träger | Träger statt Kitas; die weniger überraschende Zahl | |
| Fünf Tiles: beides | Vollständiger, bricht auf dem Handy ungleichmäßig (2+2+1) | |

**User's choice:** Stunden / Einsätze / Ø h / Kitas (Empfehlung)
**Notes:** Anhand eines ASCII-Mockups entschieden: `412.5 h Stunden | 58 Einsätze | 7.1 h Ø/Eins. | 11 Kitas`.

### Verhalten bei aktivem Kita-Filter

| Option | Description | Selected |
|--------|-------------|----------|
| Tile ersetzen | Kitas-Tile wird durch 'Anteil am Gesamtvolumen' getauscht; Kopfzeile bleibt vierspaltig (Empfehlung) | ✓ |
| Stehen lassen | Zeigt '1 Kita' — tote Kachel, wiederholt den Filter | |
| Tile ausblenden | Kopfzeile schrumpft auf drei Tiles; Layout springt | |

**User's choice:** Tile ersetzen (Empfehlung)
**Notes:** —

### Mobile-Anordnung

| Option | Description | Selected |
|--------|-------------|----------|
| 2×2-Raster | Vier Tiles in zwei Reihen; große Zahlen bleiben lesbar (Empfehlung) | |
| Eine Reihe, kleiner skaliert | Kompakt in der Höhe, aber '412.5 h' wird auf schmalen Geräten eng | ✓ |
| Kompakte Textzeile | Sehr platzsparend, verliert die Kennzahl-Anmutung | |

**User's choice:** Eine Reihe, kleiner skaliert — gegen die Empfehlung
**Notes:** Nach der Wahl als Constraint festgehalten: bei 320 px sind es ~80 px pro Kachel; die Tiles müssen schrumpfen statt überzulaufen, sonst Konflikt mit TAB-05 (kein horizontales Scrollen). Bei 320 px verifizieren.

---

## Filter-Verhalten & Leerzustand

### Kaskade Träger ↔ Kita

| Option | Description | Selected |
|--------|-------------|----------|
| Zurücksetzen | Trägerwechsel setzt Kita auf 'Alle' (Empfehlung der ersten Runde) | |
| Halten und Träger nachziehen | Kita bleibt, Träger springt auf den Träger dieser Kita | ✓ (erste Antwort) |

**User's choice (erste Runde):** Halten und Träger nachziehen
**Notes:** Die Antwort erzeugte einen Widerspruch: auf einen *Trägerwechsel* angewendet, hätte sie den Klick sichtbar rückgängig gemacht (Träger springt auf den Träger der gehaltenen Kita zurück) — der Träger-Filter wäre unbedienbar gewesen. Rückfrage gestellt, statt es so festzuschreiben.

### Kaskade — Klärungsrunde

| Option | Description | Selected |
|--------|-------------|----------|
| Kita zieht Träger, Trägerwechsel setzt Kita zurück | Beide Richtungen bedienbar (Empfehlung) | ✓ |
| Nur Trägerwechsel setzt Kita zurück | Kita-Wahl lässt Träger auf 'Alle'; Kopfzeile zeigt dann 'Alle Träger', obwohl nur einer übrig ist | |

**User's choice:** Kita zieht Träger, Trägerwechsel setzt Kita zurück (Empfehlung)
**Notes:** Anhand zweier durchgespielter Abläufe entschieden. Deckt die Absicht der ersten Antwort ab (Träger zieht nach), ohne den Träger-Filter zu blockieren.

### Inhalt des Kita-Dropdowns

| Option | Description | Selected |
|--------|-------------|----------|
| Nur mit Einsätzen im Zeitraum | Muster von `kitasInHistory`; keine Sackgassen (Empfehlung) | ✓ |
| Alle Kitas aus der Datenbank | Konstante Liste, aber garantiert leere Auswahlen möglich | |

**User's choice:** Nur mit Einsätzen im Zeitraum (Empfehlung)
**Notes:** —

### Leerzustand

| Option | Description | Selected |
|--------|-------------|----------|
| Ja, mit Ausweg | Zwei Texte plus Vorschlag/Link; fängt den Januar-Fall ab (Empfehlung) | ✓ |
| Ja, aber ohne Ausweg | Zwei Texte, keine Vorschläge | |
| Ein Text für beides | Wie HistoryView heute; im Januar ratlos leer | |

**User's choice:** Ja, mit Ausweg (Empfehlung)
**Notes:** Schließt den offenen Punkt aus der Zeitraum-Runde (Default "Dieses Jahr" im Januar).

---

## Claude's Discretion

- **Herkunfts-Ausweis (CALC-03)** — als Bereich angeboten, nicht zur Diskussion gewählt. Entscheidung in CONTEXT.md: dezente Zeile unter der Kennzahlen-Kopfzeile, nur sichtbar wenn geschätzte Einsätze vorliegen. Kein Warnbanner, keine Badges an den Tiles.
- **Button-Beschriftung und Icon** neben "Historie" — Label "Auswertung", Icon aus `lucide-vue-next`.
- **Beschriftung und Rundung der Kennzahlen** — über die bestehenden `formatHours`/`formatHm`-Helfer.
- **Ladezustand beim Range-Wechsel** — Ausgestaltung offen.
- **Monatsgrenzen und Bis-vor-Von-Verhalten** — Auswahl ab erstem erfasstem Einsatz bis aktueller Monat, ungültige Range automatisch korrigiert.

## Deferred Ideas

- **Träger-Filter-Bug in `HistoryView.vue`** — Einsätze ohne eigenen `provider_id` fallen dort aus dem Träger-Filter. In der Auswertung durch CALC-04 gelöst; die Historie bleibt in dieser Phase unangetastet. Eigener kleiner Fix.
- **Toggle "nur gebuchte Einsätze zeigen"** — neue Filter-Fähigkeit über FILT-01…06 hinaus, nicht in v1.1.
