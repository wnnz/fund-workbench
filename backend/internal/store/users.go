package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"fundanalysis/backend/internal/domain"
	"github.com/google/uuid"
)

var ErrNotFound = errors.New("not found")

func (s *Store) CreateUser(ctx context.Context, username, displayName, passwordHash, role string) (domain.User, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	displayName = strings.TrimSpace(displayName)
	if username == "" || displayName == "" {
		return domain.User{}, fmt.Errorf("username and display name are required")
	}
	if role != "admin" && role != "member" {
		return domain.User{}, fmt.Errorf("invalid role")
	}
	user := domain.User{ID: uuid.NewString(), Username: username, DisplayName: displayName, Role: role, Active: true}
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO users(id, username, display_name, password_hash, role)
		VALUES($1,$2,$3,$4,$5)
		RETURNING created_at`, user.ID, user.Username, user.DisplayName, passwordHash, user.Role).Scan(&user.CreatedAt)
	return user, err
}

func (s *Store) ListUsers(ctx context.Context) ([]domain.User, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, username, display_name, role, active, created_at FROM users ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.User
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(&user.ID, &user.Username, &user.DisplayName, &user.Role, &user.Active, &user.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, user)
	}
	return result, rows.Err()
}

func (s *Store) GetUserByUsername(ctx context.Context, username string) (domain.UserWithPassword, error) {
	var user domain.UserWithPassword
	err := s.db.QueryRowContext(ctx, `
		SELECT id, username, display_name, role, active, created_at, password_hash
		FROM users WHERE username=$1`, strings.ToLower(strings.TrimSpace(username))).Scan(
		&user.ID, &user.Username, &user.DisplayName, &user.Role, &user.Active, &user.CreatedAt, &user.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return user, ErrNotFound
	}
	return user, err
}

func (s *Store) GetUserByID(ctx context.Context, id string) (domain.User, error) {
	var user domain.User
	err := s.db.QueryRowContext(ctx, `
		SELECT id, username, display_name, role, active, created_at FROM users WHERE id=$1`, id).Scan(
		&user.ID, &user.Username, &user.DisplayName, &user.Role, &user.Active, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return user, ErrNotFound
	}
	return user, err
}

func (s *Store) SetUserActive(ctx context.Context, id string, active bool) error {
	result, err := s.db.ExecContext(ctx, `UPDATE users SET active=$2, updated_at=NOW() WHERE id=$1`, id, active)
	if err != nil {
		return err
	}
	if count, _ := result.RowsAffected(); count == 0 {
		return ErrNotFound
	}
	if !active {
		_, _ = s.db.ExecContext(ctx, `UPDATE auth_sessions SET revoked_at=NOW() WHERE user_id=$1 AND revoked_at IS NULL`, id)
	}
	return nil
}

func (s *Store) CreateSession(ctx context.Context, userID, tokenHash, csrfHash string, expiresAt time.Time) (domain.Session, error) {
	session := domain.Session{ID: uuid.NewString(), UserID: userID, TokenHash: tokenHash, CSRFHash: csrfHash, ExpiresAt: expiresAt}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO auth_sessions(id, user_id, token_hash, csrf_hash, expires_at)
		VALUES($1,$2,$3,$4,$5)`, session.ID, userID, tokenHash, csrfHash, expiresAt)
	return session, err
}

func (s *Store) GetSession(ctx context.Context, tokenHash string) (domain.Session, domain.User, error) {
	var session domain.Session
	var user domain.User
	var revoked sql.NullTime
	err := s.db.QueryRowContext(ctx, `
		SELECT s.id, s.user_id, s.token_hash, s.csrf_hash, s.expires_at, s.revoked_at,
		       u.id, u.username, u.display_name, u.role, u.active, u.created_at
		FROM auth_sessions s JOIN users u ON u.id=s.user_id
		WHERE s.token_hash=$1 AND s.expires_at > NOW() AND s.revoked_at IS NULL`, tokenHash).Scan(
		&session.ID, &session.UserID, &session.TokenHash, &session.CSRFHash, &session.ExpiresAt, &revoked,
		&user.ID, &user.Username, &user.DisplayName, &user.Role, &user.Active, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return session, user, ErrNotFound
	}
	if err == nil {
		_, _ = s.db.ExecContext(ctx, `UPDATE auth_sessions SET last_seen_at=NOW() WHERE id=$1`, session.ID)
	}
	return session, user, err
}

func (s *Store) RevokeSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE auth_sessions SET revoked_at=NOW() WHERE token_hash=$1 AND revoked_at IS NULL`, tokenHash)
	return err
}

func (s *Store) AddAudit(ctx context.Context, actorID *string, action, targetType, targetID string, details map[string]any) error {
	body, _ := json.Marshal(details)
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO audit_logs(actor_user_id, action, target_type, target_id, details)
		VALUES($1,$2,$3,$4,$5)`, actorID, action, targetType, targetID, body)
	return err
}
