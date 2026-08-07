package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"fundanalysis/backend/internal/domain"
	"github.com/google/uuid"
)

var ErrPinnedProviderUnavailable = errors.New("pinned AI provider is unavailable")

type conversationScanner interface {
	Scan(dest ...any) error
}

const conversationSelect = `id,user_id,provider_id,provider_name,protocol,base_url,model,portfolio_id,portfolio_name,
	risk_profile,title,created_at,updated_at,last_message_at`

func scanConversation(row conversationScanner) (domain.AIConversation, error) {
	var item domain.AIConversation
	var providerID, portfolioID sql.NullString
	err := row.Scan(&item.ID, &item.UserID, &providerID, &item.ProviderName, &item.Protocol, &item.BaseURL, &item.Model,
		&portfolioID, &item.PortfolioName, &item.RiskProfile, &item.Title, &item.CreatedAt,
		&item.UpdatedAt, &item.LastMessageAt)
	if providerID.Valid {
		item.ProviderID = &providerID.String
	}
	if portfolioID.Valid {
		item.PortfolioID = &portfolioID.String
	}
	return item, err
}

func (s *Store) CreateAIConversation(ctx context.Context, userID string, provider domain.AIProvider, portfolioID *string) (domain.AIConversation, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.AIConversation{}, err
	}
	defer tx.Rollback()
	var riskProfile string
	if err = tx.QueryRowContext(ctx, `SELECT risk_profile FROM users WHERE id=$1`, userID).Scan(&riskProfile); errors.Is(err, sql.ErrNoRows) {
		return domain.AIConversation{}, ErrNotFound
	} else if err != nil {
		return domain.AIConversation{}, err
	}
	portfolioName := ""
	if portfolioID != nil && strings.TrimSpace(*portfolioID) != "" {
		id := strings.TrimSpace(*portfolioID)
		if err = tx.QueryRowContext(ctx, `SELECT name FROM portfolios WHERE id=$1 AND user_id=$2`, id, userID).Scan(&portfolioName); errors.Is(err, sql.ErrNoRows) {
			return domain.AIConversation{}, ErrNotFound
		} else if err != nil {
			return domain.AIConversation{}, err
		}
		portfolioID = &id
	} else {
		portfolioID = nil
	}
	item := domain.AIConversation{
		ID: uuid.NewString(), UserID: userID, ProviderID: &provider.ID, ProviderName: provider.Name,
		Protocol: provider.Protocol, BaseURL: provider.BaseURL, Model: provider.Model, PortfolioID: portfolioID,
		PortfolioName: portfolioName, RiskProfile: riskProfile, Title: "新对话",
	}
	row := tx.QueryRowContext(ctx, `INSERT INTO ai_conversations(
		id,user_id,provider_id,provider_name,protocol,base_url,model,portfolio_id,portfolio_name,risk_profile,title
	) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING `+conversationSelect,
		item.ID, userID, provider.ID, provider.Name, provider.Protocol, provider.BaseURL, provider.Model,
		nullableStringPointer(portfolioID), portfolioName, riskProfile, item.Title)
	created, err := scanConversation(row)
	if err != nil {
		return item, err
	}
	if err = tx.Commit(); err != nil {
		return item, err
	}
	return created, nil
}

func (s *Store) ListAIConversations(ctx context.Context, userID string, limit int) ([]domain.AIConversation, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+conversationSelect+` FROM ai_conversations WHERE user_id=$1 ORDER BY last_message_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.AIConversation{}
	for rows.Next() {
		item, scanErr := scanConversation(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) GetAIConversation(ctx context.Context, userID, id string) (domain.AIConversation, error) {
	item, err := scanConversation(s.db.QueryRowContext(ctx, `SELECT `+conversationSelect+` FROM ai_conversations WHERE id=$1 AND user_id=$2`, id, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return item, ErrNotFound
	}
	return item, err
}

func (s *Store) DeleteAIConversation(ctx context.Context, userID, id string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM ai_conversations WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return err
	}
	if count, _ := result.RowsAffected(); count == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) GetPinnedAIProvider(ctx context.Context, conversation domain.AIConversation) (domain.AIProviderSecret, error) {
	if conversation.ProviderID == nil {
		return domain.AIProviderSecret{}, ErrPinnedProviderUnavailable
	}
	provider, err := s.GetAIProviderSecret(ctx, *conversation.ProviderID)
	if errors.Is(err, ErrNotFound) {
		return provider, ErrPinnedProviderUnavailable
	}
	if err != nil {
		return provider, err
	}
	if !provider.Enabled {
		return provider, ErrPinnedProviderUnavailable
	}
	provider.Name = conversation.ProviderName
	provider.Protocol = conversation.Protocol
	provider.BaseURL = conversation.BaseURL
	provider.Model = conversation.Model
	return provider, nil
}

func (s *Store) CreateAIMessage(ctx context.Context, conversationID, role, content string, target any, status, providerName, model string) (domain.AIMessage, error) {
	targetJSON, err := json.Marshal(target)
	if err != nil {
		return domain.AIMessage{}, err
	}
	item := domain.AIMessage{ID: uuid.NewString(), ConversationID: conversationID, Role: role, Content: content, TargetSnapshot: targetJSON, Status: status, ProviderName: providerName, Model: model}
	err = s.db.QueryRowContext(ctx, `INSERT INTO ai_messages(id,conversation_id,role,content,target_snapshot,status,provider_name,model)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING sequence_number,created_at,updated_at`,
		item.ID, conversationID, role, content, targetJSON, status, providerName, model).Scan(&item.SequenceNumber, &item.CreatedAt, &item.UpdatedAt)
	if err == nil {
		_, _ = s.db.ExecContext(ctx, `UPDATE ai_conversations SET updated_at=NOW(),last_message_at=NOW() WHERE id=$1`, conversationID)
	}
	return item, err
}

func (s *Store) UpdateAIMessage(ctx context.Context, id, content, status, errorCode string) error {
	return s.UpdateAIMessageWithUsage(ctx, id, content, status, errorCode, domain.AITokenUsage{})
}

func (s *Store) UpdateAIMessageWithUsage(ctx context.Context, id, content, status, errorCode string, usage domain.AITokenUsage) error {
	result, err := s.db.ExecContext(ctx, `UPDATE ai_messages SET content=$2,status=$3,error_code=$4,
		input_tokens=$5,output_tokens=$6,total_tokens=$7,token_usage_estimated=$8,updated_at=NOW() WHERE id=$1`,
		id, content, status, errorCode, usage.InputTokens, usage.OutputTokens, usage.TotalTokens, usage.Estimated)
	if err != nil {
		return err
	}
	if count, _ := result.RowsAffected(); count == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ListAIMessages(ctx context.Context, conversationID string, limit int) ([]domain.AIMessage, error) {
	query := `SELECT id,conversation_id,sequence_number,role,content,target_snapshot,status,provider_name,model,error_code,
		input_tokens,output_tokens,total_tokens,token_usage_estimated,created_at,updated_at
		FROM ai_messages WHERE conversation_id=$1 ORDER BY sequence_number`
	args := []any{conversationID}
	if limit > 0 {
		query = `SELECT id,conversation_id,sequence_number,role,content,target_snapshot,status,provider_name,model,error_code,
			input_tokens,output_tokens,total_tokens,token_usage_estimated,created_at,updated_at FROM (
			SELECT * FROM ai_messages WHERE conversation_id=$1 ORDER BY sequence_number DESC LIMIT $2
		) recent ORDER BY sequence_number`
		args = append(args, limit)
	}
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.AIMessage{}
	for rows.Next() {
		var item domain.AIMessage
		if err = rows.Scan(&item.ID, &item.ConversationID, &item.SequenceNumber, &item.Role, &item.Content,
			&item.TargetSnapshot, &item.Status, &item.ProviderName, &item.Model, &item.ErrorCode,
			&item.InputTokens, &item.OutputTokens, &item.TotalTokens, &item.TokenUsageEstimated,
			&item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) SetAIConversationTitle(ctx context.Context, userID, id, title string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE ai_conversations SET title=$3,updated_at=NOW() WHERE id=$1 AND user_id=$2 AND title='新对话'`, id, userID, title)
	if err != nil {
		return err
	}
	_, _ = result.RowsAffected()
	return nil
}

func nullableStringPointer(value *string) any {
	if value == nil || *value == "" {
		return nil
	}
	return *value
}
