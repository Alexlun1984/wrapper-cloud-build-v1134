package auth

import "testing"

func TestHashAndVerifyPassword(t *testing.T) {
	salt, hash, err := HashPassword("Student8pass")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	ok, err := VerifyPassword("Student8pass", salt, hash, PasswordIterations)
	if err != nil || !ok {
		t.Fatalf("verify ok=%v err=%v", ok, err)
	}
	ok, err = VerifyPassword("wrong-password", salt, hash, PasswordIterations)
	if err != nil || ok {
		t.Fatalf("wrong password should fail ok=%v err=%v", ok, err)
	}
}

func TestEncodePasswordRecordRoundTrip(t *testing.T) {
	salt, hash, err := HashPassword("Student8pass")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	encoded := EncodePasswordRecord(salt, hash)
	ok, err := VerifyEncodedPassword("Student8pass", encoded)
	if err != nil || !ok {
		t.Fatalf("verify encoded ok=%v err=%v", ok, err)
	}
}

func TestInviteCodesEqual(t *testing.T) {
	if !InviteCodesEqual("  abc  ", "abc") {
		t.Fatal("trimmed codes should match")
	}
	if InviteCodesEqual("abc", "abd") {
		t.Fatal("different codes must not match")
	}
	if InviteCodesEqual("", "abc") {
		t.Fatal("empty provided must not match expected")
	}
}
