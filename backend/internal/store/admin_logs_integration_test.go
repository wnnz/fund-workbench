package store

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"fundanalysis/backend/internal/database"
	"fundanalysis/backend/internal/domain"
	"github.com/google/uuid"
)

func TestListAdminLogsPostgres(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration test")
	}
	ctx := context.Background()
	db, err := database.Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err = database.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	st := New(db)
	suffix := strings.ReplaceAll(uuid.NewString(), "-", "")[:10]
	user, err := st.CreateUser(ctx, "log_"+suffix, "Log User "+suffix, "hash", "member")
	if err != nil {
		t.Fatal(err)
	}
	conversationID := uuid.NewString()
	jobID := ""
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), `DELETE FROM audit_logs WHERE actor_user_id=$1 OR target_id=$1`, user.ID)
		if jobID != "" {
			_, _ = db.ExecContext(context.Background(), `DELETE FROM sync_jobs WHERE id=$1`, jobID)
		}
		_, _ = db.ExecContext(context.Background(), `DELETE FROM users WHERE id=$1`, user.ID)
	})
	_, err = db.ExecContext(ctx, `INSERT INTO ai_conversations(id,user_id,provider_name,protocol,base_url,model,risk_profile,title)
		VALUES($1,$2,'Log Provider','openai_responses','https://example.test','log-model','balanced',$3)`, conversationID, user.ID, "Log Conversation "+suffix)
	if err != nil {
		t.Fatal(err)
	}
	question := "unique admin log question " + suffix
	if _, err = st.CreateAIMessage(ctx, conversationID, "user", question, map[string]any{"route": "/funds/000001"}, "complete", "", ""); err != nil {
		t.Fatal(err)
	}
	answer, err := st.CreateAIMessage(ctx, conversationID, "assistant", "answer "+suffix, map[string]any{}, "streaming", "Log Provider", "log-model")
	if err != nil {
		t.Fatal(err)
	}
	if err = st.UpdateAIMessageWithUsage(ctx, answer.ID, "answer "+suffix, "complete", "", domain.AITokenUsage{InputTokens: 12, OutputTokens: 4, TotalTokens: 16}); err != nil {
		t.Fatal(err)
	}
	if err = st.AddAudit(ctx, &user.ID, "auth.login", "user", user.ID, map[string]any{"success": true, "ipAddress": "127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	job, err := st.CreateJob(ctx, "refresh_research", map[string]any{"test": suffix}, &user.ID)
	if err != nil {
		t.Fatal(err)
	}
	jobID = job.ID
	if err = st.UpdateJob(ctx, job.ID, "completed", 100, "done "+suffix); err != nil {
		t.Fatal(err)
	}

	logs, err := st.ListAdminLogs(ctx, AdminLogFilter{Query: suffix, UserID: user.ID, Page: 1, PageSize: 30})
	if err != nil {
		t.Fatal(err)
	}
	if logs.Total < 3 {
		t.Fatalf("expected AI, audit and job logs, got %+v", logs)
	}
	aiLogs, err := st.ListAdminLogs(ctx, AdminLogFilter{Query: question, EventType: "ai_user_message", Status: "complete", Page: 1, PageSize: 30})
	if err != nil {
		t.Fatal(err)
	}
	if aiLogs.Total != 1 || len(aiLogs.Items) != 1 || aiLogs.Items[0].Message != question || aiLogs.Items[0].ActorUserID != user.ID {
		t.Fatalf("unexpected AI log result: %+v", aiLogs)
	}
	from := time.Now().Add(-time.Minute)
	to := time.Now().Add(time.Minute)
	jobLogs, err := st.ListAdminLogs(ctx, AdminLogFilter{UserID: user.ID, EventType: "sync_job", Status: "completed", From: &from, To: &to, Page: 1, PageSize: 30})
	if err != nil || jobLogs.Total != 1 {
		t.Fatalf("unexpected job log result: %+v %v", jobLogs, err)
	}
}
