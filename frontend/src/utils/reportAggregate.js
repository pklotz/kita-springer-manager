import { diffMinutes, requiredBreakMinutes } from './time'

// aggregateReport builds the shared Träger→Kita aggregation consumed by the
// report table (Plan 04) and the CSV export (Plan 05) — both MUST read from
// this single function so their numbers are identical by construction
// (D-13). Pure function, no DOM/Vue dependency.
//
// `considered` is the already-filtered, already-enriched array from
// ReportsView.vue: each item carries `.provider` (effective provider, with
// `.id`, `.name`, `.color_hex`, `.min_break_minutes`), `.kita` (`.name`),
// `.kita_id`, `.start_time`, `.end_time`, `.hours` ({ minutes, source }).
export function aggregateReport(considered) {
  const totalMinutes = considered.reduce((sum, a) => sum + a.hours.minutes, 0)

  // Group by provider, then nested by kita within that provider.
  const providerGroups = new Map()
  for (const a of considered) {
    const providerId = a.provider?.id || ''
    if (!providerGroups.has(providerId)) {
      providerGroups.set(providerId, {
        providerId,
        providerName: a.provider?.name || '',
        providerColor: a.provider?.color_hex || '',
        items: [],
        kitaGroups: new Map(),
      })
    }
    const pg = providerGroups.get(providerId)
    pg.items.push(a)

    const kitaId = a.kita_id
    if (!pg.kitaGroups.has(kitaId)) {
      pg.kitaGroups.set(kitaId, {
        kitaId,
        kitaName: a.kita?.name || '',
        providerColor: a.provider?.color_hex || '',
        items: [],
      })
    }
    pg.kitaGroups.get(kitaId).items.push(a)
  }

  // Plan/Ist (D-08): booked-only assignments contribute to the comparison.
  // Same formula as the estimated branch of assignmentHours (gross minus
  // required break), reusing the imported time.js helpers directly.
  const planIstFor = (items) => {
    let planMin = 0
    let istMin = 0
    let hasComparison = false
    for (const a of items) {
      if (a.hours.source !== 'booked') continue
      hasComparison = true
      const gross = diffMinutes(a.start_time, a.end_time)
      const required = requiredBreakMinutes(gross, a.provider?.min_break_minutes || 0)
      planMin += Math.max(0, gross - required)
      istMin += a.hours.minutes
    }
    return { planMin, istMin, deviationMin: istMin - planMin, hasComparison }
  }

  const providers = Array.from(providerGroups.values()).map((pg) => {
    const count = pg.items.length
    const minutes = pg.items.reduce((sum, a) => sum + a.hours.minutes, 0)
    const sharePercent = totalMinutes ? Math.round((minutes / totalMinutes) * 100) : 0
    const { planMin, istMin, deviationMin, hasComparison } = planIstFor(pg.items)

    const kitas = Array.from(pg.kitaGroups.values())
      .map((kg) => {
        const kCount = kg.items.length
        const kMinutes = kg.items.reduce((sum, a) => sum + a.hours.minutes, 0)
        const avgMin = kCount ? Math.round(kMinutes / kCount) : 0
        const kPlanIst = planIstFor(kg.items)
        return {
          kitaId: kg.kitaId,
          kitaName: kg.kitaName,
          providerColor: kg.providerColor,
          count: kCount,
          minutes: kMinutes,
          avgMin,
          planMin: kPlanIst.planMin,
          istMin: kPlanIst.istMin,
          deviationMin: kPlanIst.deviationMin,
          hasComparison: kPlanIst.hasComparison,
        }
      })
      .sort((a, b) => {
        if (b.count !== a.count) return b.count - a.count
        if (b.minutes !== a.minutes) return b.minutes - a.minutes
        return a.kitaName.localeCompare(b.kitaName)
      })

    return {
      providerId: pg.providerId,
      providerName: pg.providerName,
      providerColor: pg.providerColor,
      count,
      minutes,
      sharePercent,
      planMin,
      istMin,
      deviationMin,
      hasComparison,
      kitas,
    }
  }).sort((a, b) => {
    if (b.minutes !== a.minutes) return b.minutes - a.minutes
    return a.providerName.localeCompare(b.providerName)
  })

  const totals = providers.reduce(
    (acc, p) => ({
      count: acc.count + p.count,
      minutes: acc.minutes + p.minutes,
      planMin: acc.planMin + p.planMin,
      istMin: acc.istMin + p.istMin,
      deviationMin: acc.deviationMin + p.deviationMin,
      hasComparison: acc.hasComparison || p.hasComparison,
    }),
    { count: 0, minutes: 0, planMin: 0, istMin: 0, deviationMin: 0, hasComparison: false },
  )

  return { providers, totals }
}
