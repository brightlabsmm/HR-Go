package security_test

import (
	"testing"

	"hrgo/backend/internal/shared/security"
)

// Claims.UserID and the embedded RegisteredClaims.Subject share the "sub" JSON
// key. The shallower field wins when parsing, so only UserID carries the actor.
func TestParsedTokenCarriesAccountIDInUserIDOnly(t *testing.T) {
	tokens := security.NewTokenManager("test-secret")
	raw, _, err := tokens.GenerateWorkspaceToken("account-1", "org-1", "", "", "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := tokens.ValidateToken(raw)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != "account-1" {
		t.Fatalf("UserID = %q, want account-1", claims.UserID)
	}
	if claims.Subject != "" {
		t.Fatalf("Subject = %q; it is expected to stay empty, handlers must use UserID", claims.Subject)
	}
}
