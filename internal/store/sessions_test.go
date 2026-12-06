package store

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/pak/kita-springer-manager/internal/db"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func countSessions(t *testing.T, d *sql.DB) int {
	t.Helper()
	var n int
	if err := d.QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSessionCreateStoresOnlyHash(t *testing.T) {
	d := openTestDB(t)
	now := time.Now()
	tok, err := CreateSession(d, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(tok) != 64 {
		t.Fatalf("token len %d", len(tok))
	}
	var n int
	d.QueryRow(`SELECT COUNT(*) FROM sessions WHERE token_hash = ?`, tok).Scan(&n)
	if n != 0 {
		t.Fatal("raw token stored")
	}
	ok, err := ValidateSession(d, tok, now)
	if err != nil || !ok {
		t.Fatalf("expected valid, got %v %v", ok, err)
	}
	for _, bad := range []string{"", "unknown"} {
		ok, err := ValidateSession(d, bad, now)
		if err != nil || ok {
			t.Fatalf("%q should be invalid", bad)
		}
	}
}

func TestSessionIdleExpiry(t *testing.T) {
	d := openTestDB(t)
	now := time.Now()
	tok, _ := CreateSession(d, now)
	ok, _ := ValidateSession(d, tok, now.Add(SessionIdleTimeout+time.Minute))
	if ok {
		t.Fatal("idle session should expire")
	}
	if countSessions(t, d) != 0 {
		t.Fatal("row should be deleted")
	}
}

func TestSessionAbsoluteExpiry(t *testing.T) {
	d := openTestDB(t)
	now := time.Now()
	tok, _ := CreateSession(d, now)
	// keep alive with regular activity
	for i := 1; i <= 30*4; i++ {
		ok, _ := ValidateSession(d, tok, now.Add(time.Duration(i)*6*time.Hour))
		if !ok {
			t.Fatalf("expired too early at step %d", i)
		}
	}
	ok, _ := ValidateSession(d, tok, now.Add(SessionAbsoluteTimeout+6*time.Hour))
	if ok {
		t.Fatal("absolute expiry expected")
	}
	if countSessions(t, d) != 0 {
		t.Fatal("row should be deleted")
	}
}

func TestSessionTouchThrottle(t *testing.T) {
	d := openTestDB(t)
	now := time.Now()
	tok, _ := CreateSession(d, now)
	lastSeen := func() int64 {
		var v int64
		d.QueryRow(`SELECT last_seen FROM sessions`).Scan(&v)
		return v
	}
	ValidateSession(d, tok, now.Add(30*time.Second))
	if lastSeen() != now.Unix() {
		t.Fatal("last_seen should not change within a minute")
	}
	ValidateSession(d, tok, now.Add(2*time.Minute))
	if lastSeen() != now.Add(2*time.Minute).Unix() {
		t.Fatal("last_seen should be updated")
	}
}

func TestSessionDeleteAndPurge(t *testing.T) {
	d := openTestDB(t)
	now := time.Now()
	a, _ := CreateSession(d, now)
	b, _ := CreateSession(d, now)
	if err := DeleteSession(d, a); err != nil {
		t.Fatal(err)
	}
	if ok, _ := ValidateSession(d, a, now); ok {
		t.Fatal("a should be gone")
	}
	if ok, _ := ValidateSession(d, b, now); !ok {
		t.Fatal("b should remain")
	}
	if err := DeleteAllSessions(d); err != nil {
		t.Fatal(err)
	}
	if countSessions(t, d) != 0 {
		t.Fatal("expected empty")
	}

	CreateSession(d, now.Add(-9*time.Hour))
	CreateSession(d, now)
	n, err := PurgeExpiredSessions(d, now)
	if err != nil || n != 1 {
		t.Fatalf("purge n=%d err=%v", n, err)
	}
	if countSessions(t, d) != 1 {
		t.Fatal("one should remain")
	}
}
