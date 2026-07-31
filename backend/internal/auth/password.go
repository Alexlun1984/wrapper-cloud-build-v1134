package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

const (
	PasswordIterations = 210_000
	PasswordSaltBytes  = 24
	PasswordHashBytes  = 32
)

const passwordRecordPrefix = "pbkdf2-sha256"

// HashPassword derives a PBKDF2-SHA256 hash with a fresh random salt.
func HashPassword(password string) (salt, hash []byte, err error) {
	salt = make([]byte, PasswordSaltBytes)
	if _, err = rand.Read(salt); err != nil {
		return nil, nil, fmt.Errorf("generate password salt: %w", err)
	}
	hash, err = pbkdf2.Key(sha256.New, password, salt, PasswordIterations, PasswordHashBytes)
	if err != nil {
		return nil, nil, fmt.Errorf("derive password hash: %w", err)
	}
	return salt, hash, nil
}

// VerifyPassword compares password against salt/hash using constant-time compare.
func VerifyPassword(password string, salt, expectedHash []byte, iterations int) (bool, error) {
	if iterations < 1 || len(salt) == 0 || len(expectedHash) == 0 {
		return false, nil
	}
	actual, err := pbkdf2.Key(sha256.New, password, salt, iterations, len(expectedHash))
	if err != nil {
		return false, fmt.Errorf("derive password hash: %w", err)
	}
	return subtle.ConstantTimeCompare(actual, expectedHash) == 1, nil
}

// EncodePasswordRecord stores salt+hash as a single opaque string for in-memory stores.
func EncodePasswordRecord(salt, hash []byte) string {
	return fmt.Sprintf("%s$%d$%s$%s",
		passwordRecordPrefix,
		PasswordIterations,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	)
}

// VerifyEncodedPassword verifies a password against EncodePasswordRecord output.
func VerifyEncodedPassword(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != passwordRecordPrefix {
		return false, nil
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil {
		return false, nil
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return false, nil
	}
	hash, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return false, nil
	}
	return VerifyPassword(password, salt, hash, iterations)
}

// InviteCodesEqual compares invite codes in constant time after trim.
func InviteCodesEqual(provided, expected string) bool {
	provided = strings.TrimSpace(provided)
	expected = strings.TrimSpace(expected)
	if len(provided) != len(expected) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1
}
