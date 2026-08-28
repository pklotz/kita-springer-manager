---
quick_id: 260828-pt3
slug: kalender-reload-button
date: 2026-08-28
status: complete
---

# Summary: Reload-Button im Kalender

## Was geändert wurde

**`frontend/src/views/CalendarView.vue`**
- `RefreshCw` aus `lucide-vue-next` importiert.
- `reloading`-Ref ergänzt.
- `reload()`-Funktion: verhindert Doppel-Klicks, setzt `reloading=true`,
  `await load()`, im `finally` zurück auf `false`.
- Button "Aktualisieren" als erstes Element der Toolbar-Reihe über
  "Nächste Einsätze". Icon rotiert (`animate-spin`) während des Ladens,
  Button `disabled` solange.

## Warum

Kalender lädt Daten nur bei `onMounted`. Nach einem Import waren neue Einsätze
erst nach Neu-Mounten sichtbar. Als installierte PWA fehlt ein sichtbarer
Browser-Reload — der Button liefert eine explizite Aktualisierung ohne
Navigation.

## Verifikation

- `vite build` → erfolgreich, CalendarView-Chunk neu gebaut.

## Hinweis

`load()` ruft `assignmentsApi.list()` (alle Einsätze), `providersApi.list()`
und `loadClosures()` auf — der Button aktualisiert damit die gesamte
Kalender-Ansicht inkl. der frisch importierten Einsätze.
