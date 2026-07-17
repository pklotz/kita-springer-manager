// effectiveProvider resolves an assignment's provider: its own provider_id,
// or (for manual entries where provider_id is empty) its Kita's provider_id.
// kitas/providers are plain arrays (unwrap .value at the call site).
export function effectiveProvider(a, kitas, providers) {
  let pid = a.provider_id
  if (!pid) {
    const kita = kitas.find(k => k.id === a.kita_id)
    pid = kita?.provider_id || ''
  }
  if (!pid) return null
  return providers.find(p => p.id === pid) || null
}
