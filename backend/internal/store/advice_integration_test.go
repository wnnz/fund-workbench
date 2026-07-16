package store

import (
	"context"
	"os"
	"testing"

	"fundanalysis/backend/internal/database"
)

func TestListAnalysisCandidateCodesPostgres(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration test")
	}
	db, err := database.Open(context.Background(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	codes, err := New(db).ListAnalysisCandidateCodes(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(codes) > 30 {
		t.Fatalf("candidate count = %d, want at most 30", len(codes))
	}
}
