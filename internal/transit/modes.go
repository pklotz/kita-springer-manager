package transit

import "strings"

// Transport mode identifiers used throughout the app (German-friendly tokens).
const (
	ModeBus   = "bus"
	ModeTram  = "tram"
	ModeSBahn = "s-bahn"
	ModeZug   = "zug"
)

// validModes is the canonical set of the four selectable modes.
var validModes = map[string]bool{
	ModeBus:   true,
	ModeTram:  true,
	ModeSBahn: true,
	ModeZug:   true,
}

// CategoryToMode maps an opendata.ch journey category (e.g. "T","B","S","IC")
// to one of the four app modes. Matching is case-insensitive.
//
// Mapping mirrors the category set used in the frontend (ConnectionCard.vue):
//   - "T"            → tram
//   - "B"            → bus
//   - "S","SN"       → s-bahn
//   - "IC","ICE","IR","RE","R","EC" → zug
//
// Any unknown or empty category falls back to "zug" (documented catch-all): the
// upstream API uses many rail categories, so an unmapped one is treated as a
// long-distance train rather than being silently dropped from a filtered result.
func CategoryToMode(category string) string {
	switch strings.ToUpper(strings.TrimSpace(category)) {
	case "T":
		return ModeTram
	case "B":
		return ModeBus
	case "S", "SN":
		return ModeSBahn
	case "IC", "ICE", "IR", "RE", "R", "EC":
		return ModeZug
	default:
		// Unknown/empty rail category → treat as long-distance train.
		return ModeZug
	}
}

// NormalizeModes validates and de-duplicates a list of requested modes.
//
// The filter is considered INACTIVE (active=false, normalized=nil) when:
//   - the list is empty, or
//   - the list contains all four valid modes (equivalent to "no restriction"), or
//   - no valid mode remains after dropping unknown tokens.
//
// Unknown tokens are dropped defensively (the modes query param is untrusted
// free-form input). When the filter is active, normalized holds the unique set
// of valid modes preserving first-seen order.
func NormalizeModes(modes []string) (normalized []string, active bool) {
	seen := map[string]bool{}
	for _, m := range modes {
		mm := strings.ToLower(strings.TrimSpace(m))
		if !validModes[mm] || seen[mm] {
			continue
		}
		seen[mm] = true
		normalized = append(normalized, mm)
	}
	// Empty after filtering, or all four selected → no restriction.
	if len(normalized) == 0 || len(normalized) == len(validModes) {
		return nil, false
	}
	return normalized, true
}

// CoarseTransportations maps app modes to opendata.ch `transportations` tokens
// for the coarse server-side pre-filter. s-bahn and zug both collapse to "train"
// (the upstream API cannot distinguish them); the result is de-duplicated.
//
// Note: this coarse filter alone is insufficient to separate S-Bahn from
// long-distance trains — the precise per-leg pass in FilterConnections does that.
func CoarseTransportations(modes []string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(tok string) {
		if !seen[tok] {
			seen[tok] = true
			out = append(out, tok)
		}
	}
	for _, m := range modes {
		switch strings.ToLower(strings.TrimSpace(m)) {
		case ModeTram:
			add("tram")
		case ModeBus:
			add("bus")
		case ModeSBahn, ModeZug:
			add("train")
		}
	}
	return out
}

// FilterConnections keeps a connection only if EVERY journey-bearing section maps
// (via CategoryToMode) to one of the allowed modes. Walk-only sections
// (Journey == nil) are ignored. `allowed` is expected to be a normalized,
// non-empty set (see NormalizeModes); callers should skip filtering entirely when
// the filter is inactive.
func FilterConnections(conns []Connection, allowed []string) []Connection {
	allowSet := map[string]bool{}
	for _, m := range allowed {
		allowSet[strings.ToLower(strings.TrimSpace(m))] = true
	}
	out := make([]Connection, 0, len(conns))
	for _, c := range conns {
		ok := true
		for _, s := range c.Sections {
			if s.Journey == nil {
				continue // walk section
			}
			if !allowSet[CategoryToMode(s.Journey.Category)] {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, c)
		}
	}
	return out
}
