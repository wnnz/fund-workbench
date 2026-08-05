package config

import "testing"

func TestDatabaseURLOverridesOnlyHost(t *testing.T) {
	got, err := databaseURL("postgres://fund_app:p%40ss@127.0.0.1:55432/fund_analysis?sslmode=disable", "postgres:5432")
	if err != nil {
		t.Fatal(err)
	}
	want := "postgres://fund_app:p%40ss@postgres:5432/fund_analysis?sslmode=disable"
	if got != want {
		t.Fatalf("databaseURL() = %q, want %q", got, want)
	}
}

func TestDatabaseURLWithoutOverrideIsUnchanged(t *testing.T) {
	const want = "postgres://fund_app:secret@127.0.0.1:5432/fund_analysis?sslmode=disable"
	got, err := databaseURL(want, "")
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("databaseURL() = %q, want %q", got, want)
	}
}
