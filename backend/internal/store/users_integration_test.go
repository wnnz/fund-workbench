package store

import (
	"context"
	"os"
	"sync"
	"testing"

	"fundanalysis/backend/internal/database"
)

func TestConcurrentFirstRegistrationCreatesOneAdmin(t *testing.T) {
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
	start := make(chan struct{})
	results := make(chan string, 2)
	errors := make(chan error, 2)
	var wg sync.WaitGroup
	for _, username := range []string{"first_user", "second_user"} {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			<-start
			user, registerErr := st.RegisterUser(ctx, name, name, "test-password-hash")
			if registerErr != nil {
				errors <- registerErr
				return
			}
			results <- user.Role
		}(username)
	}
	close(start)
	wg.Wait()
	close(results)
	close(errors)
	for registerErr := range errors {
		t.Fatal(registerErr)
	}
	admins, members := 0, 0
	for role := range results {
		if role == "admin" {
			admins++
		}
		if role == "member" {
			members++
		}
	}
	if admins != 1 || members != 1 {
		t.Fatalf("expected one admin and one member, got admins=%d members=%d", admins, members)
	}
}
