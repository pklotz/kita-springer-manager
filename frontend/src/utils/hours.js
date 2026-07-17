import { netWorkMinutes, diffMinutes, requiredBreakMinutes } from './time'

// assignmentHours returns { minutes, source } for one assignment: real
// actual-time net minutes when booked, otherwise a planned-time estimate
// (gross minus required break) with source flagged as estimated.
//
// `a.provider` must already be the EFFECTIVE provider (result of
// effectiveProvider from the provider helper module) — this function does
// not resolve the provider itself and does not import that module;
// enrichment happens in the caller.
export function assignmentHours(a) {
  const hasActual = a.actual_start_time || a.actual_end_time
  if (hasActual) {
    return {
      minutes: netWorkMinutes(a.actual_start_time, a.actual_break_minutes, a.actual_end_time),
      source: 'booked',
    }
  }
  const gross = diffMinutes(a.start_time, a.end_time)
  const required = requiredBreakMinutes(gross, a.provider?.min_break_minutes || 0)
  return {
    minutes: Math.max(0, gross - required),
    source: 'estimated',
  }
}
