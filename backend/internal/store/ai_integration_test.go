package store

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"fundanalysis/backend/internal/database"
	"fundanalysis/backend/internal/domain"
	"github.com/google/uuid"
)

func TestAIProviderConversationAndOwnershipPostgres(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration test")
	}
	ctx := context.Background()
	db, err := database.Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = database.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	st := New(db)
	suffix := uuid.NewString()
	user1, err := st.CreateUser(ctx, "ai_owner_"+suffix[:8], "AI Owner", "hash", "member")
	if err != nil {
		t.Fatal(err)
	}
	user2, err := st.CreateUser(ctx, "ai_other_"+suffix[:8], "AI Other", "hash", "member")
	if err != nil {
		t.Fatal(err)
	}
	tokenSeed := strings.ReplaceAll(suffix, "-", "")
	if _, err = st.CreateSession(ctx, user1.ID, tokenSeed+tokenSeed, strings.Repeat("b", 64), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	var originalDefault string
	_ = db.QueryRowContext(ctx, `SELECT id FROM ai_providers WHERE is_default LIMIT 1`).Scan(&originalDefault)
	createdIDs := []string{}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), `DELETE FROM users WHERE id IN ($1,$2)`, user1.ID, user2.ID)
		_, _ = db.ExecContext(context.Background(), `UPDATE ai_providers SET is_default=FALSE WHERE id = ANY($1)`, createdIDs)
		if originalDefault != "" {
			_, _ = db.ExecContext(context.Background(), `UPDATE ai_providers SET enabled=TRUE,is_default=TRUE WHERE id=$1`, originalDefault)
		}
		_, _ = db.ExecContext(context.Background(), `DELETE FROM ai_providers WHERE id = ANY($1)`, createdIDs)
	})

	user1, err = st.UpdateRiskProfile(ctx, user1.ID, domain.RiskGrowth)
	if err != nil || user1.RiskProfile != domain.RiskGrowth {
		t.Fatalf("risk profile update failed: %+v %v", user1, err)
	}
	provider1, err := st.CreateAIProvider(ctx, user1.ID, domain.AIProvider{Name: "test-one-" + suffix, Protocol: domain.AIProtocolOpenAIResponses, BaseURL: "https://example.test", Model: "model-one", MaxOutputTokens: 256, Enabled: true}, []byte("encrypted-one"), "••••one")
	if err != nil {
		t.Fatal(err)
	}
	createdIDs = append(createdIDs, provider1.ID)
	provider1, err = st.SetDefaultAIProvider(ctx, user1.ID, provider1.ID)
	if err != nil || !provider1.IsDefault {
		t.Fatalf("set default failed: %+v %v", provider1, err)
	}
	provider2, err := st.CreateAIProvider(ctx, user1.ID, domain.AIProvider{Name: "test-two-" + suffix, Protocol: domain.AIProtocolAnthropic, BaseURL: "https://example.test", Model: "model-two", MaxOutputTokens: 256, Enabled: true}, []byte("encrypted-two"), "••••two")
	if err != nil {
		t.Fatal(err)
	}
	createdIDs = append(createdIDs, provider2.ID)
	provider1.Model = "model-one-edited"
	provider1, err = st.UpdateAIProvider(ctx, user1.ID, provider1.ID, provider1, nil, "", false)
	if err != nil {
		t.Fatal(err)
	}
	retained, err := st.GetAIProviderSecret(ctx, provider1.ID)
	if err != nil || string(retained.EncryptedAPIKey) != "encrypted-one" || retained.KeyHint != "••••one" {
		t.Fatalf("blank key should retain encrypted value: %+v %v", retained, err)
	}
	disabledDefault := provider1
	disabledDefault.Enabled = false
	if _, err = st.UpdateAIProvider(ctx, user1.ID, provider1.ID, disabledDefault, nil, "", false); !errors.Is(err, ErrDefaultProviderProtected) {
		t.Fatalf("expected default disable protection, got %v", err)
	}

	portfolio, err := st.CreatePortfolio(ctx, user1.ID, domain.Portfolio{Name: "AI portfolio " + suffix})
	if err != nil {
		t.Fatal(err)
	}
	conversation, err := st.CreateAIConversation(ctx, user1.ID, provider1, &portfolio.ID)
	if err != nil {
		t.Fatal(err)
	}
	if conversation.Model != "model-one-edited" || conversation.RiskProfile != domain.RiskGrowth || conversation.PortfolioID == nil {
		t.Fatalf("conversation snapshots not pinned: %+v", conversation)
	}
	if _, err = st.CreateAIConversation(ctx, user2.ID, provider1, &portfolio.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected portfolio ownership error, got %v", err)
	}
	if _, err = st.GetAIConversation(ctx, user2.ID, conversation.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected conversation isolation error, got %v", err)
	}
	if _, err = st.SetDefaultAIProvider(ctx, user1.ID, provider2.ID); err != nil {
		t.Fatal(err)
	}
	providers, err := st.ListAIProviders(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defaultCount := 0
	for _, item := range providers {
		if item.IsDefault {
			defaultCount++
		}
	}
	if defaultCount != 1 {
		t.Fatalf("expected exactly one default provider, got %d", defaultCount)
	}
	loaded, err := st.GetAIConversation(ctx, user1.ID, conversation.ID)
	if err != nil || loaded.ProviderName != provider1.Name || loaded.Model != "model-one-edited" {
		t.Fatalf("default switch changed pinned conversation: %+v %v", loaded, err)
	}
	if err = st.DeleteAIProvider(ctx, provider2.ID); !errors.Is(err, ErrDefaultProviderProtected) {
		t.Fatalf("expected default delete protection, got %v", err)
	}
	if _, err = st.CreateAIMessage(ctx, conversation.ID, "user", "question", map[string]string{"target": "value"}, "complete", "", ""); err != nil {
		t.Fatal(err)
	}
	message, err := st.CreateAIMessage(ctx, conversation.ID, "assistant", "partial", map[string]string{}, "streaming", provider1.Name, conversation.Model)
	if err != nil {
		t.Fatal(err)
	}
	if err = st.UpdateAIMessageWithUsage(ctx, message.ID, "partial answer", "cancelled", "cancelled", domain.AITokenUsage{InputTokens: 12, OutputTokens: 3, TotalTokens: 15}); err != nil {
		t.Fatal(err)
	}
	messages, err := st.ListAIMessages(ctx, conversation.ID, 20)
	if err != nil || len(messages) != 2 || messages[1].Status != "cancelled" || messages[1].Content != "partial answer" || messages[1].TotalTokens != 15 {
		t.Fatalf("cancelled message not preserved: %+v %v", messages, err)
	}
	usage, err := st.GetAIRateLimitUsage(ctx, user1.ID, time.Now().Add(-time.Hour))
	if err != nil || usage.MessageCount != 1 || usage.TotalTokens != 15 {
		t.Fatalf("AI usage was not aggregated: %+v %v", usage, err)
	}
	users, err := st.ListUsers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var adminUser *domain.AdminUser
	for index := range users {
		if users[index].ID == user1.ID {
			adminUser = &users[index]
			break
		}
	}
	if adminUser == nil || adminUser.LastLoginAt == nil || adminUser.AIMessageCount != 1 || adminUser.AITotalTokens != 15 {
		t.Fatalf("admin user statistics missing: %+v", adminUser)
	}
}
