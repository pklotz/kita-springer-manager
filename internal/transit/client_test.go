package transit

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func statusServer(code int, body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(code)
		_, _ = w.Write([]byte(body))
	}))
}

func TestClientConnectionsStatusSnippet(t *testing.T) {
	srv := statusServer(429, "Rate limit exceeded")
	defer srv.Close()
	_, err := NewClientWithBaseURL(srv.URL).GetConnections("a", "b", "2026-12-10", "07:00", 3, false, nil)
	if err == nil || !strings.Contains(err.Error(), "429") || !strings.Contains(err.Error(), "Rate limit exceeded") {
		t.Fatalf("unexpected err: %v", err)
	}
}

func TestClientConnectionsBodyBounded(t *testing.T) {
	srv := statusServer(500, strings.Repeat("x", 5000))
	defer srv.Close()
	_, err := NewClientWithBaseURL(srv.URL).GetConnections("a", "b", "d", "t", 3, false, nil)
	if err == nil || len(err.Error()) >= 400 {
		t.Fatalf("error not bounded: %v", err)
	}
}

func TestClientConnectionsOK(t *testing.T) {
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_, _ = w.Write([]byte(`{"connections":[{"duration":"00d00:10:00"}]}`))
	}))
	defer srv.Close()
	res, err := NewClientWithBaseURL(srv.URL).GetConnections("a", "b", "d", "t", 3, false, nil)
	if err != nil || len(res.Connections) != 1 {
		t.Fatalf("res=%v err=%v", res, err)
	}
	if path != "/connections" {
		t.Fatalf("path=%q", path)
	}
}

func TestClientConnectionsNetworkError(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	_, err := NewClientWithBaseURL(url).GetConnections("a", "b", "d", "t", 3, false, nil)
	if err == nil || !strings.HasPrefix(err.Error(), "transit connections:") {
		t.Fatalf("unexpected err: %v", err)
	}
}

func TestClientSearchStopsStatus(t *testing.T) {
	srv := statusServer(503, "maintenance")
	defer srv.Close()
	_, err := NewClientWithBaseURL(srv.URL).SearchStops("bern")
	if err == nil || !strings.Contains(err.Error(), "503") || !strings.Contains(err.Error(), "maintenance") {
		t.Fatalf("unexpected err: %v", err)
	}
}

func TestJourneyFlexStringDecode(t *testing.T) {
	cases := map[string]string{
		`{"categoryCode":5,"number":"2"}`:     "5|2",
		`{"categoryCode":"5","number":12}`:    "5|12",
		`{"categoryCode":null,"number":null}`: "|",
		`{}`:                                  "|",
	}
	for in, want := range cases {
		var j Journey
		if err := json.Unmarshal([]byte(in), &j); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if got := string(j.CategoryCode) + "|" + string(j.Number); got != want {
			t.Errorf("%s: got %q, want %q", in, got, want)
		}
	}
}
