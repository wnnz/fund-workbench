package store

import (
	"context"
	"os"
	"testing"

	"fundanalysis/backend/internal/database"
)

func TestJobLifecyclePostgres(t *testing.T) {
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
	job, err := st.CreateJob(ctx, "integration_test", map[string]any{"test": true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = st.UpdateJob(ctx, job.ID, "running", 25, "running"); err != nil {
		t.Fatal(err)
	}
	current, err := st.GetJob(ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.Status != "running" || current.Progress != 25 {
		t.Fatalf("unexpected running job: %+v", current)
	}
	if err = st.UpdateJob(ctx, job.ID, "completed", 100, "done"); err != nil {
		t.Fatal(err)
	}
	current, err = st.GetJob(ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.Status != "completed" || current.CompletedAt == nil {
		t.Fatalf("unexpected completed job: %+v", current)
	}
}
