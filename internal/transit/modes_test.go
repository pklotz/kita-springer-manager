package transit

import (
	"reflect"
	"sort"
	"testing"
)

func TestCategoryToMode(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"T", "tram"},
		{"t", "tram"},
		{"B", "bus"},
		{"b", "bus"},
		{"S", "s-bahn"},
		{"s", "s-bahn"},
		{"SN", "s-bahn"},
		{"sn", "s-bahn"},
		{"IC", "zug"},
		{"ic", "zug"},
		{"ICE", "zug"},
		{"IR", "zug"},
		{"RE", "zug"},
		{"R", "zug"},
		{"EC", "zug"},
		// Unknown / empty → catch-all "zug" so unknown rail isn't silently dropped.
		{"", "zug"},
		{"FUN", "zug"},
		{"unknown", "zug"},
	}
	for _, c := range cases {
		if got := CategoryToMode(c.in); got != c.want {
			t.Errorf("CategoryToMode(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestIsFilterActive(t *testing.T) {
	cases := []struct {
		name  string
		in    []string
		want  bool
		norm  []string
	}{
		{"empty → inactive", nil, false, nil},
		{"empty slice → inactive", []string{}, false, nil},
		{"all four → inactive", []string{"bus", "tram", "s-bahn", "zug"}, false, nil},
		{"all four unordered → inactive", []string{"zug", "s-bahn", "bus", "tram"}, false, nil},
		{"only unknown → inactive", []string{"flugzeug", "schiff"}, false, nil},
		{"single valid → active", []string{"s-bahn"}, true, []string{"s-bahn"}},
		{"valid + unknown → active, unknown dropped", []string{"bus", "rakete"}, true, []string{"bus"}},
		{"duplicates collapsed", []string{"bus", "bus"}, true, []string{"bus"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			norm, active := NormalizeModes(c.in)
			if active != c.want {
				t.Errorf("NormalizeModes(%v) active = %v, want %v", c.in, active, c.want)
			}
			if c.want {
				gotSorted := append([]string(nil), norm...)
				wantSorted := append([]string(nil), c.norm...)
				sort.Strings(gotSorted)
				sort.Strings(wantSorted)
				if !reflect.DeepEqual(gotSorted, wantSorted) {
					t.Errorf("NormalizeModes(%v) = %v, want %v", c.in, norm, c.norm)
				}
			}
		})
	}
}

func TestCoarseTransportations(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want []string
	}{
		{"tram only", []string{"tram"}, []string{"tram"}},
		{"bus only", []string{"bus"}, []string{"bus"}},
		{"s-bahn → train", []string{"s-bahn"}, []string{"train"}},
		{"zug → train", []string{"zug"}, []string{"train"}},
		{"s-bahn + zug → single train (deduped)", []string{"s-bahn", "zug"}, []string{"train"}},
		{"bus + s-bahn → bus,train", []string{"bus", "s-bahn"}, []string{"bus", "train"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := CoarseTransportations(c.in)
			gotSorted := append([]string(nil), got...)
			wantSorted := append([]string(nil), c.want...)
			sort.Strings(gotSorted)
			sort.Strings(wantSorted)
			if !reflect.DeepEqual(gotSorted, wantSorted) {
				t.Errorf("CoarseTransportations(%v) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

func journeySection(cat string) Section {
	return Section{Journey: &Journey{Category: cat}}
}

func walkSection() Section {
	return Section{Walk: &Walk{Duration: 5}}
}

func TestFilterConnections(t *testing.T) {
	// (a) all-tram connection kept when tram allowed (walk sections ignored).
	allTram := Connection{Sections: []Section{walkSection(), journeySection("T"), journeySection("T"), walkSection()}}
	// (b) connection with one zug leg dropped when only s-bahn allowed.
	sbahnPlusZug := Connection{Sections: []Section{journeySection("S"), journeySection("IC")}}
	// pure s-bahn kept when only s-bahn allowed
	pureSbahn := Connection{Sections: []Section{journeySection("S"), walkSection()}}

	t.Run("tram allowed keeps all-tram, walk ignored", func(t *testing.T) {
		out := FilterConnections([]Connection{allTram}, []string{"tram"})
		if len(out) != 1 {
			t.Fatalf("expected 1 connection kept, got %d", len(out))
		}
	})

	t.Run("only s-bahn drops connection containing zug leg", func(t *testing.T) {
		out := FilterConnections([]Connection{sbahnPlusZug, pureSbahn}, []string{"s-bahn"})
		if len(out) != 1 {
			t.Fatalf("expected 1 connection kept (pure s-bahn), got %d", len(out))
		}
		// the kept one must be the pure s-bahn (2 sections incl. walk)
		if len(out[0].Sections) != 2 {
			t.Errorf("kept wrong connection")
		}
	})

	t.Run("walk-only connection always kept", func(t *testing.T) {
		walkOnly := Connection{Sections: []Section{walkSection(), walkSection()}}
		out := FilterConnections([]Connection{walkOnly}, []string{"bus"})
		if len(out) != 1 {
			t.Fatalf("expected walk-only connection kept, got %d", len(out))
		}
	})
}
