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
func TestPasswordAllowsShortValue(t *testing.T) {
	hash, err := HashPassword("1")
	if err != nil || !VerifyPassword(hash, "1") {
		t.Fatal("non-empty password should be accepted")
	}
	if _, err = HashPassword(""); err == nil {
		t.Fatal("empty password should fail")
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
