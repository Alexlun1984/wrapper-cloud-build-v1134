package auth

import "testing"

func TestMemoryTokenStoreIssuesAndAuthenticates(t *testing.T) {
	store := NewMemoryTokenStore()
	token, err := store.Issue(Actor{
		ID: "STUDENT-1", Role: "approver", DisplayName: "Owner", Email: "marsianinp6@gmail.com",
	})
	if err != nil || token == "" {
		t.Fatalf("issue: token=%q err=%v", token, err)
	}
	actor, ok := store.Authenticate(token)
	if !ok || actor.Email != "marsianinp6@gmail.com" || actor.Role != "approver" {
		t.Fatalf("authenticate: %+v ok=%v", actor, ok)
	}
	if _, ok := store.Authenticate("apr.unknown"); ok {
		t.Fatal("unknown token must fail")
	}
}
