package store

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

const (
	// SessionIdleTimeout is the inactivity window after which a session expires.
	SessionIdleTimeout = 8 * time.Hour
	// SessionAbsoluteTimeout is the hard lifetime limit of a session.
	SessionAbsoluteTimeout = 30 * 24 * time.Hour

	sessionTouchInterval = time.Minute
)

func hashSessionToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// CreateSession stores a new session and returns the raw token (64 hex chars).
// Only the SHA-256 hash is persisted.
func CreateSession(db *sql.DB, now time.Time) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("session token: %w", err)
	}
	raw := hex.EncodeToString(b)
	if _, err := db.Exec(
		`INSERT INTO sessions (token_hash, created_at, last_seen) VALUES (?, ?, ?)`,
		hashSessionToken(raw), now.Unix(), now.Unix(),
	); err != nil {
		return "", fmt.Errorf("insert session: %w", err)
	}
	return raw, nil
}

// ValidateSession reports whether raw identifies a live session. Expired
// sessions are deleted. last_seen is refreshed at most once per minute.
func ValidateSession(db *sql.DB, raw string, now time.Time) (bool, error) {
	if raw == "" {
		return false, nil
	}
	h := hashSessionToken(raw)
	var created, last int64
	err := db.QueryRow(`SELECT created_at, last_seen FROM sessions WHERE token_hash = ?`, h).Scan(&created, &last)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lookup session: %w", err)
	}
	n := now.Unix()
	if time.Duration(n-last)*time.Second > SessionIdleTimeout ||
		time.Duration(n-created)*time.Second > SessionAbsoluteTimeout {
		if _, err := db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, h); err != nil {
			return false, fmt.Errorf("delete expired session: %w", err)
		}
		return false, nil
	}
	if time.Duration(n-last)*time.Second > sessionTouchInterval {
		if _, err := db.Exec(`UPDATE sessions SET last_seen = ? WHERE token_hash = ?`, n, h); err != nil {
			return false, fmt.Errorf("touch session: %w", err)
		}
	}
	return true, nil
}

// DeleteSession removes the session identified by the raw token.
func DeleteSession(db *sql.DB, raw string) error {
	if raw == "" {
		return nil
	}
	if _, err := db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, hashSessionToken(raw)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// DeleteAllSessions invalidates every session.
func DeleteAllSessions(db *sql.DB) error {
	if _, err := db.Exec(`DELETE FROM sessions`); err != nil {
		return fmt.Errorf("delete all sessions: %w", err)
	}
	return nil
}

// PurgeExpiredSessions deletes expired rows and returns how many were removed.
func PurgeExpiredSessions(db *sql.DB, now time.Time) (int64, error) {
	res, err := db.Exec(`DELETE FROM sessions WHERE last_seen < ? OR created_at < ?`,
		now.Add(-SessionIdleTimeout).Unix(), now.Add(-SessionAbsoluteTimeout).Unix())
	if err != nil {
		return 0, fmt.Errorf("purge sessions: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("purge sessions: %w", err)
	}
	return n, nil
}
