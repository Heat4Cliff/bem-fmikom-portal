package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/security"
)

type RefreshSession struct {
	ID             int64
	UserID         int64
	FamilyID       string
	ExpiresAt      time.Time
	RevokedAt      sql.NullTime
	RotatedFrom    sql.NullInt64
	IPAddress      string
	LastIPAddress  string
	IPChangeCount  int
	LastIPChangeAt sql.NullTime
	UserAgentHash  string
	CreatedAt      time.Time
}

type Sessions struct{ db *sql.DB }

func NewSessions(db *sql.DB) *Sessions { return &Sessions{db: db} }

func (repository *Sessions) FamilyStartedAt(ctx context.Context, tx *sql.Tx, familyID string) (time.Time, error) {
	var started time.Time
	if err := tx.QueryRowContext(ctx, `SELECT MIN(created_at) FROM refresh_sessions WHERE family_id = ?`, familyID).Scan(&started); err != nil {
		return time.Time{}, fmt.Errorf("read refresh session start")
	}
	return started.UTC(), nil
}

func (repository *Sessions) FindByHashForUpdate(ctx context.Context, tx *sql.Tx, hash string) (RefreshSession, error) {
	var session RefreshSession
	var ipAddress, lastIPAddress, userAgentHash sql.NullString
	err := tx.QueryRowContext(ctx, `SELECT id, user_id, family_id, expires_at, revoked_at, rotated_from_id, ip_address, last_ip_address, ip_change_count, last_ip_change_at, user_agent_hash, created_at FROM refresh_sessions WHERE token_hash = ? FOR UPDATE`, hash).
		Scan(&session.ID, &session.UserID, &session.FamilyID, &session.ExpiresAt, &session.RevokedAt, &session.RotatedFrom, &ipAddress, &lastIPAddress, &session.IPChangeCount, &session.LastIPChangeAt, &userAgentHash, &session.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return RefreshSession{}, ErrNotFound
		}
		return RefreshSession{}, fmt.Errorf("read refresh session")
	}
	session.IPAddress = ipAddress.String
	session.LastIPAddress = lastIPAddress.String
	session.UserAgentHash = userAgentHash.String
	if session.LastIPAddress == "" {
		session.LastIPAddress = session.IPAddress
	}
	return session, nil
}

func (repository *Sessions) FindLatestByFamilyID(ctx context.Context, familyID string) (RefreshSession, time.Time, error) {
	var session RefreshSession
	var ipAddress, lastIPAddress, userAgentHash sql.NullString
	err := repository.db.QueryRowContext(ctx, `SELECT id, user_id, family_id, expires_at, revoked_at, rotated_from_id, ip_address, last_ip_address, ip_change_count, last_ip_change_at, user_agent_hash, created_at FROM refresh_sessions WHERE family_id = ? ORDER BY id DESC LIMIT 1`, familyID).
		Scan(&session.ID, &session.UserID, &session.FamilyID, &session.ExpiresAt, &session.RevokedAt, &session.RotatedFrom, &ipAddress, &lastIPAddress, &session.IPChangeCount, &session.LastIPChangeAt, &userAgentHash, &session.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return RefreshSession{}, time.Time{}, ErrNotFound
		}
		return RefreshSession{}, time.Time{}, fmt.Errorf("read latest refresh session")
	}
	session.IPAddress = ipAddress.String
	session.LastIPAddress = lastIPAddress.String
	session.UserAgentHash = userAgentHash.String
	if session.LastIPAddress == "" {
		session.LastIPAddress = session.IPAddress
	}
	var started time.Time
	if err := repository.db.QueryRowContext(ctx, `SELECT MIN(created_at) FROM refresh_sessions WHERE family_id = ?`, familyID).Scan(&started); err != nil {
		return RefreshSession{}, time.Time{}, fmt.Errorf("read refresh session family start")
	}
	return session, started.UTC(), nil
}

func (repository *Sessions) Create(ctx context.Context, tx *sql.Tx, session RefreshSession, tokenHash, ipAddress, userAgent string) error {
	uaHash := security.HashUserAgent(userAgent)
	if _, err := tx.ExecContext(ctx, `INSERT INTO refresh_sessions (user_id, token_hash, family_id, expires_at, rotated_from_id, ip_address, last_ip_address, user_agent, user_agent_hash) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, session.UserID, tokenHash, session.FamilyID, session.ExpiresAt.UTC(), nullableInt64(session.RotatedFrom), nullableString(ipAddress), nullableString(ipAddress), nullableString(limitString(userAgent, 255)), nullableString(uaHash)); err != nil {
		return fmt.Errorf("insert refresh session")
	}
	return nil
}

func (repository *Sessions) UpdateSessionNetwork(ctx context.Context, id int64, lastIP string, changeCount int, changedAt time.Time) error {
	if _, err := repository.db.ExecContext(ctx, `UPDATE refresh_sessions SET last_ip_address = ?, ip_change_count = ?, last_ip_change_at = ? WHERE id = ?`, nullableString(lastIP), changeCount, changedAt.UTC(), id); err != nil {
		return fmt.Errorf("update session network")
	}
	return nil
}

func (repository *Sessions) Revoke(ctx context.Context, tx *sql.Tx, id int64, at time.Time) error {
	if _, err := tx.ExecContext(ctx, `UPDATE refresh_sessions SET revoked_at = COALESCE(revoked_at, ?) WHERE id = ?`, at.UTC(), id); err != nil {
		return fmt.Errorf("revoke refresh session")
	}
	return nil
}

func (repository *Sessions) RevokeFamily(ctx context.Context, tx *sql.Tx, familyID string, at time.Time) error {
	return repository.RevokeFamilyWithReason(ctx, tx, familyID, at, "")
}

func (repository *Sessions) RevokeFamilyWithReason(ctx context.Context, tx *sql.Tx, familyID string, at time.Time, reason string) error {
	if reason != "" {
		if _, err := tx.ExecContext(ctx, `UPDATE refresh_sessions SET revoked_at = COALESCE(revoked_at, ?), revoke_reason = COALESCE(revoke_reason, ?) WHERE family_id = ?`, at.UTC(), limitString(reason, 64), familyID); err != nil {
			return fmt.Errorf("revoke refresh session family")
		}
		return nil
	}
	if _, err := tx.ExecContext(ctx, `UPDATE refresh_sessions SET revoked_at = COALESCE(revoked_at, ?) WHERE family_id = ?`, at.UTC(), familyID); err != nil {
		return fmt.Errorf("revoke refresh session family")
	}
	return nil
}

func (repository *Sessions) RevokeAllUserSessions(ctx context.Context, tx *sql.Tx, userID int64, at time.Time, reason string) error {
	if _, err := tx.ExecContext(ctx, `UPDATE refresh_sessions SET revoked_at = COALESCE(revoked_at, ?), revoke_reason = COALESCE(revoke_reason, ?) WHERE user_id = ? AND revoked_at IS NULL`, at.UTC(), limitString(reason, 64), userID); err != nil {
		return fmt.Errorf("revoke all user sessions")
	}
	return nil
}

func (repository *Sessions) RevokeHash(ctx context.Context, tx *sql.Tx, tokenHash string, at time.Time) (int64, error) {
	var session RefreshSession
	err := tx.QueryRowContext(ctx, `SELECT id, family_id FROM refresh_sessions WHERE token_hash = ? FOR UPDATE`, tokenHash).Scan(&session.ID, &session.FamilyID)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("read logout refresh session")
	}
	if err := repository.RevokeFamily(ctx, tx, session.FamilyID, at); err != nil {
		return 0, err
	}
	var userID int64
	if err := tx.QueryRowContext(ctx, `SELECT user_id FROM refresh_sessions WHERE id = ?`, session.ID).Scan(&userID); err != nil {
		return 0, fmt.Errorf("read logout actor")
	}
	return userID, nil
}

func nullableInt64(value sql.NullInt64) any {
	if value.Valid {
		return value.Int64
	}
	return nil
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func limitString(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}
