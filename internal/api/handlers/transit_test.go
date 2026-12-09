package handlers

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/pak/kita-springer-manager/internal/db"
	"github.com/pak/kita-springer-manager/internal/models"
	"github.com/pak/kita-springer-manager/internal/store"
	"github.com/pak/kita-springer-manager/internal/transit"
)

func transitFixture(t *testing.T, homeStop string, srvHandler http.HandlerFunc) (*Handler, string, *int32) {
	t.Helper()
	var count int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&count, 1)
		srvHandler(w, r)
	}))
	t.Cleanup(srv.Close)

	holder, err := db.NewHolder(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	k := &models.Kita{Name: "Testkita", StopName: "Bern, Bahnhof", Stops: []string{"Bern, Bahnhof", "Bern, Helvetiaplatz"}, Groups: []string{}}
	if err := store.CreateKita(holder.DB(), k); err != nil {
		t.Fatal(err)
	}
	a := &models.Assignment{KitaID: k.ID, Date: "2026-12-10", StartTime: "07:30", EndTime: "16:00", Status: models.StatusScheduled, Source: models.SourceManual}
	if err := store.CreateAssignment(holder.DB(), a); err != nil {
		t.Fatal(err)
	}
	s, err := store.GetSettings(holder.DB())
	if err != nil || s == nil {
		t.Fatalf("settings: %v", err)
	}
	s.HomeStop = homeStop
	if err := store.SaveSettings(holder.DB(), s); err != nil {
		t.Fatal(err)
	}
	return New(holder, transit.NewClientWithBaseURL(srv.URL)), a.ID, &count
}

func callConnections(h *Handler, id string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", "/api/transit/connections?assignment_id="+id, nil)
	rec := httptest.NewRecorder()
	h.GetConnections(rec, req)
	return rec
}

func TestGetConnectionsNoHomeStop(t *testing.T) {
	h, id, count := transitFixture(t, "", func(w http.ResponseWriter, r *http.Request) {})
	rec := callConnections(h, id)
	if rec.Code != 422 || !strings.Contains(rec.Body.String(), "Keine Heim-Haltestelle") {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	if atomic.LoadInt32(count) != 0 {
		t.Fatalf("API called %d times", *count)
	}
}

func TestGetConnectionsAllStopsFail(t *testing.T) {
	h, id, count := transitFixture(t, "Bern, Wankdorf", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		_, _ = w.Write([]byte("boom"))
	})
	rec := callConnections(h, id)
	body := rec.Body.String()
	if rec.Code != 502 || !strings.Contains(body, "ÖV-API nicht erreichbar") {
		t.Fatalf("code=%d body=%s", rec.Code, body)
	}
	if strings.Contains(body, "boom") || strings.Contains(body, "500") {
		t.Fatalf("leaked detail: %s", body)
	}
	if atomic.LoadInt32(count) != 2 {
		t.Fatalf("requests=%d", *count)
	}
}

func TestGetConnectionsPartialFailure(t *testing.T) {
	h, id, _ := transitFixture(t, "Bern, Wankdorf", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("to") == "Bern, Bahnhof" {
			w.WriteHeader(500)
			return
		}
		_, _ = w.Write([]byte(`{"connections":[{"duration":"00d00:10:00"}]}`))
	})
	rec := callConnections(h, id)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "00d00:10:00") {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestGetConnectionsEmpty(t *testing.T) {
	h, id, _ := transitFixture(t, "Bern, Wankdorf", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"connections":[]}`))
	})
	rec := callConnections(h, id)
	if rec.Code != 502 || !strings.Contains(rec.Body.String(), "Keine Verbindungen gefunden") {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
}
