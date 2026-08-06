package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"fundanalysis/backend/internal/domain"
	"github.com/google/uuid"
)

var (
	ErrDefaultProviderProtected = errors.New("default AI provider cannot be disabled or deleted")
	ErrProviderDisabled         = errors.New("AI provider is disabled")
)

type providerScanner interface {
	Scan(dest ...any) error
}

const providerSelect = `id,name,protocol,base_url,model,reasoning_effort,max_output_tokens,enabled,is_default,
	(encrypted_api_key IS NOT NULL),key_hint,created_at,updated_at`

func scanProvider(row providerScanner) (domain.AIProvider, error) {
	var item domain.AIProvider
	err := row.Scan(&item.ID, &item.Name, &item.Protocol, &item.BaseURL, &item.Model,
		&item.ReasoningEffort, &item.MaxOutputTokens, &item.Enabled, &item.IsDefault, &item.KeyConfigured,
		&item.KeyHint, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func (s *Store) ListAIProviders(ctx context.Context) ([]domain.AIProvider, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+providerSelect+` FROM ai_providers ORDER BY is_default DESC,name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.AIProvider{}
	for rows.Next() {
		item, scanErr := scanProvider(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) CreateAIProvider(ctx context.Context, actorID string, item domain.AIProvider, encryptedKey []byte, keyHint string) (domain.AIProvider, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return item, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext('fundanalysis:ai-provider-default'))`); err != nil {
		return item, err
	}
	var hasDefault bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM ai_providers WHERE enabled AND is_default)`).Scan(&hasDefault); err != nil {
		return item, err
	}
	item.ID = uuid.NewString()
	item.IsDefault = item.Enabled && !hasDefault
	row := tx.QueryRowContext(ctx, `INSERT INTO ai_providers(
		id,name,protocol,base_url,model,reasoning_effort,encrypted_api_key,key_hint,max_output_tokens,enabled,is_default,created_by,updated_by
	) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$12) RETURNING `+providerSelect,
		item.ID, item.Name, item.Protocol, item.BaseURL, item.Model, item.ReasoningEffort, nullableBytes(encryptedKey), keyHint,
		item.MaxOutputTokens, item.Enabled, item.IsDefault, actorID)
	created, err := scanProvider(row)
	if err != nil {
		return item, err
	}
	if err = tx.Commit(); err != nil {
		return item, err
	}
	return created, nil
}

func (s *Store) UpdateAIProvider(ctx context.Context, actorID, id string, item domain.AIProvider, encryptedKey []byte, keyHint string, replaceKey bool) (domain.AIProvider, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return item, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext('fundanalysis:ai-provider-default'))`); err != nil {
		return item, err
	}
	var currentDefault bool
	var currentKey []byte
	var currentHint string
	err = tx.QueryRowContext(ctx, `SELECT is_default,encrypted_api_key,key_hint FROM ai_providers WHERE id=$1 FOR UPDATE`, id).Scan(&currentDefault, &currentKey, &currentHint)
	if errors.Is(err, sql.ErrNoRows) {
		return item, ErrNotFound
	}
	if err != nil {
		return item, err
	}
	if currentDefault && !item.Enabled {
		return item, ErrDefaultProviderProtected
	}
	if !replaceKey {
		encryptedKey, keyHint = currentKey, currentHint
	}
	item.IsDefault = currentDefault
	if item.Enabled && !item.IsDefault {
		var hasDefault bool
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM ai_providers WHERE enabled AND is_default AND id<>$1)`, id).Scan(&hasDefault); err != nil {
			return item, err
		}
		item.IsDefault = !hasDefault
	}
	row := tx.QueryRowContext(ctx, `UPDATE ai_providers SET name=$2,protocol=$3,base_url=$4,model=$5,reasoning_effort=$6,
		encrypted_api_key=$7,key_hint=$8,max_output_tokens=$9,enabled=$10,is_default=$11,updated_by=$12,updated_at=NOW()
		WHERE id=$1 RETURNING `+providerSelect,
		id, item.Name, item.Protocol, item.BaseURL, item.Model, item.ReasoningEffort, nullableBytes(encryptedKey), keyHint,
		item.MaxOutputTokens, item.Enabled, item.IsDefault, actorID)
	updated, err := scanProvider(row)
	if err != nil {
		return item, err
	}
	if err = tx.Commit(); err != nil {
		return item, err
	}
	return updated, nil
}

func (s *Store) SetDefaultAIProvider(ctx context.Context, actorID, id string) (domain.AIProvider, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.AIProvider{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext('fundanalysis:ai-provider-default'))`); err != nil {
		return domain.AIProvider{}, err
	}
	var enabled bool
	if err = tx.QueryRowContext(ctx, `SELECT enabled FROM ai_providers WHERE id=$1 FOR UPDATE`, id).Scan(&enabled); errors.Is(err, sql.ErrNoRows) {
		return domain.AIProvider{}, ErrNotFound
	} else if err != nil {
		return domain.AIProvider{}, err
	}
	if !enabled {
		return domain.AIProvider{}, ErrProviderDisabled
	}
	if _, err = tx.ExecContext(ctx, `UPDATE ai_providers SET is_default=FALSE,updated_at=NOW(),updated_by=$1 WHERE is_default`, actorID); err != nil {
		return domain.AIProvider{}, err
	}
	row := tx.QueryRowContext(ctx, `UPDATE ai_providers SET is_default=TRUE,updated_at=NOW(),updated_by=$2 WHERE id=$1 RETURNING `+providerSelect, id, actorID)
	item, err := scanProvider(row)
	if err != nil {
		return domain.AIProvider{}, err
	}
	if err = tx.Commit(); err != nil {
		return domain.AIProvider{}, err
	}
	return item, nil
}

func (s *Store) DeleteAIProvider(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var isDefault bool
	if err = tx.QueryRowContext(ctx, `SELECT is_default FROM ai_providers WHERE id=$1 FOR UPDATE`, id).Scan(&isDefault); errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	if isDefault {
		return ErrDefaultProviderProtected
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM ai_providers WHERE id=$1`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) GetAIProviderSecret(ctx context.Context, id string) (domain.AIProviderSecret, error) {
	return getProviderSecret(s.db.QueryRowContext(ctx, `SELECT `+providerSelect+`,encrypted_api_key FROM ai_providers WHERE id=$1`, id))
}

func (s *Store) GetDefaultAIProviderSecret(ctx context.Context) (domain.AIProviderSecret, error) {
	return getProviderSecret(s.db.QueryRowContext(ctx, `SELECT `+providerSelect+`,encrypted_api_key FROM ai_providers WHERE enabled AND is_default LIMIT 1`))
}

func getProviderSecret(row providerScanner) (domain.AIProviderSecret, error) {
	var item domain.AIProviderSecret
	err := row.Scan(&item.ID, &item.Name, &item.Protocol, &item.BaseURL, &item.Model,
		&item.ReasoningEffort, &item.MaxOutputTokens, &item.Enabled, &item.IsDefault, &item.KeyConfigured,
		&item.KeyHint, &item.CreatedAt, &item.UpdatedAt, &item.EncryptedAPIKey)
	if errors.Is(err, sql.ErrNoRows) {
		return item, ErrNotFound
	}
	return item, err
}

func nullableBytes(value []byte) any {
	if len(value) == 0 {
		return nil
	}
	return value
}

func ValidateAIProviderForStore(item domain.AIProvider) error {
	if item.Name == "" || item.BaseURL == "" || item.Model == "" || !domain.ValidAIProtocol(item.Protocol) {
		return fmt.Errorf("invalid AI provider")
	}
	if item.MaxOutputTokens < 64 || item.MaxOutputTokens > 8192 {
		return fmt.Errorf("invalid max output tokens")
	}
	if !validReasoningEffort(item.ReasoningEffort) {
		return fmt.Errorf("invalid reasoning effort")
	}
	return nil
}

func validReasoningEffort(value string) bool {
	if len(value) > 32 {
		return false
	}
	for _, char := range value {
		if (char < '0' || char > '9') && (char < 'a' || char > 'z') && (char < 'A' || char > 'Z') && char != '-' && char != '_' && char != '.' {
			return false
		}
	}
	return true
}
