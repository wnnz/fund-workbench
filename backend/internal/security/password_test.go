package security

import "testing"

func TestPasswordRoundTrip(t *testing.T) {
	hash, err := HashPassword("long-test-password")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword(hash, "long-test-password") {
		t.Fatal("valid password rejected")
	}
	if VerifyPassword(hash, "wrong-password") {
		t.Fatal("invalid password accepted")
	}
}
func TestPasswordMinimumLength(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("short password should fail")
	}
}
func TestTokensAreRandomAndHashStable(t *testing.T) {
	a, _ := RandomToken(32)
	b, _ := RandomToken(32)
	if a == b {
		t.Fatal("tokens should differ")
	}
	if TokenHash(a) != TokenHash(a) {
		t.Fatal("token hash must be stable")
	}
}
