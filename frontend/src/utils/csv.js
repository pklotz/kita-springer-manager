import { aggregateReport } from './reportAggregate'
import { showToast } from '../toast'

// csvNumber: always one decimal place, comma as decimal separator, never
// blank for zero. formatHours(0) from time.js returns '' which would be
// indistinguishable from the "no comparison possible" '–' cell — csv.js
// deliberately does NOT reuse formatHours for this reason.
function csvNumber(minutes) {
  const hours = minutes / 60
  return hours.toFixed(1).replace('.', ',')
}

// deviationPercent mirrors the ReportsTable.vue Plan/Ist percent formula:
// rounded percent of plan, 0 when planMin is 0 (avoids division by zero).
function deviationPercent(deviationMin, planMin) {
  if (!planMin) return 0
  return Math.round((deviationMin / planMin) * 100)
}

// escapeCsvField neutralizes formula injection (T-03-09: any leading
// = + - @ gets a leading apostrophe BEFORE quoting, so Excel/LibreOffice
// never evaluate a Träger/Kita name as a formula) and applies RFC 4180
// quoting for fields containing the delimiter, a quote, or a line break.
function escapeCsvField(value) {
  let s = value == null ? '' : String(value)
  if (/^[=+\-@]/.test(s)) {
    s = "'" + s
  }
  if (/[;"\r\n]/.test(s)) {
    s = '"' + s.replace(/"/g, '""') + '"'
  }
  return s
}

// slug: lowercase, German umlauts transliterated FIRST, then spaces to
// hyphens, then anything outside [a-z0-9-] stripped.
function slug(s) {
  return String(s || '')
    .toLowerCase()
    .replace(/ä/g, 'ae')
    .replace(/ö/g, 'oe')
    .replace(/ü/g, 'ue')
    .replace(/ß/g, 'ss')
    .replace(/\s+/g, '-')
    .replace(/[^a-z0-9-]/g, '')
}

// Fixed column set (D-13) — identical for Träger, Kita and the grand-total
// row so the export reads as one flat table, exactly what ReportsTable.vue
// shows expanded.
const CSV_HEADER = [
  'Ebene', 'Träger', 'Kita', 'Einsätze', 'Stunden', 'Anteil',
  'Ø Stunden/Einsatz', 'Plan (h)', 'Ist (h)', 'Abweichung (h)', 'Abweichung (%)',
]

function buildRows(considered) {
  const { providers, totals } = aggregateReport(considered)
  const rows = [CSV_HEADER]

  for (const p of providers) {
    rows.push([
      'Träger',
      p.providerName,
      '',
      String(p.count),
      csvNumber(p.minutes),
      p.sharePercent + '%',
      '',
      p.hasComparison ? csvNumber(p.planMin) : '–',
      p.hasComparison ? csvNumber(p.istMin) : '–',
      p.hasComparison ? csvNumber(p.deviationMin) : '–',
      p.hasComparison ? deviationPercent(p.deviationMin, p.planMin) + '%' : '–',
    ])

    for (const k of p.kitas) {
      rows.push([
        'Kita',
        p.providerName,
        k.kitaName,
        String(k.count),
        csvNumber(k.minutes),
        '',
        csvNumber(k.avgMin),
        k.hasComparison ? csvNumber(k.planMin) : '–',
        k.hasComparison ? csvNumber(k.istMin) : '–',
        k.hasComparison ? csvNumber(k.deviationMin) : '–',
        k.hasComparison ? deviationPercent(k.deviationMin, k.planMin) + '%' : '–',
      ])
    }
  }

  // Grand-total row: totals has neither sharePercent nor avgMin, so Anteil
  // is hardcoded to 100% (mirrors the table's total row) and Ø
  // Stunden/Einsatz stays blank (same convention as the Träger rows above).
  rows.push([
    'Total',
    '',
    '',
    String(totals.count),
    csvNumber(totals.minutes),
    '100%',
    '',
    totals.hasComparison ? csvNumber(totals.planMin) : '–',
    totals.hasComparison ? csvNumber(totals.istMin) : '–',
    totals.hasComparison ? csvNumber(totals.deviationMin) : '–',
    totals.hasComparison ? deviationPercent(totals.deviationMin, totals.planMin) + '%' : '–',
  ])

  return rows
}

function buildFilename(meta) {
  const { fromMonth, toMonth, providerName, kitaName } = meta || {}
  let name = `auswertung_${fromMonth}_${toMonth}`
  if (providerName) name += `_${slug(providerName)}`
  if (kitaName) name += `_${slug(kitaName)}`
  return name + '.csv'
}

// exportReportCsv builds an Excel-friendly CSV of the same Träger→Kita
// aggregation ReportsTable.vue renders (D-13) and triggers a client-side
// download — no network call, no backend involvement.
//
// `considered` — the already-filtered/enriched assignment array from
// ReportsView.vue (same input aggregateReport already consumes for the
// table, guaranteeing identical numbers by construction).
// `meta` — { fromMonth, toMonth, providerName, kitaName } for the filename
// (D-14); pass empty strings for providerName/kitaName when no filter is
// active.
export function exportReportCsv(considered, meta) {
  try {
    const rows = buildRows(considered)
    const csvBody = rows.map((row) => row.map(escapeCsvField).join(';')).join('\r\n')
    // BOM (D-15): \uFEFF is a JS escape sequence producing the UTF-8 BOM
    // byte at runtime — never paste a literal invisible BOM character here.
    const csvString = '\uFEFF' + csvBody
    const blob = new Blob([csvString], { type: 'text/csv;charset=utf-8' })

    const objUrl = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = objUrl
    a.download = buildFilename(meta)
    document.body.appendChild(a)
    a.click()
    a.remove()
    URL.revokeObjectURL(objUrl)
  } catch (err) {
    showToast('Export fehlgeschlagen — bitte erneut versuchen.', 'error')
  }
}
