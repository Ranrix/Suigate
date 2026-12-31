package password

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// changeRequiredPrefix marks a temporary password without changing the database schema.
const changeRequiredPrefix = "must_change:"

// Digest of the legacy fixed reset password. Accounts still using it are forced to change at login.
const legacyDefaultPasswordSHA256 = "8d969eef6ecad3c29a3a629280e686cf0c3f5d5a86aff3ca12020c923adc6c92"

var dummyHash []byte

func init() {
	dummyHash, _ = bcrypt.GenerateFromPassword([]byte("invalid-user-timing-placeholder"), bcrypt.DefaultCost)
}

// Hash creates a normal password hash that does not require a password change.
func Hash(plain string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(hash), err
}

// GenerateTemporary returns a cryptographically random temporary password.
func GenerateTemporary() (string, error) {
	raw := make([]byte, 18)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// HashTemporary creates a hash that requires the user to change the password after login.
func HashTemporary(plain string) (string, error) {
	hash, err := Hash(plain)
	if err != nil {
		return "", err
	}
	return changeRequiredPrefix + hash, nil
}

// Verify compares a password with a normal or temporary hash and reports whether a change is required.
func Verify(stored, plain string) (bool, error) {
	changeRequired := strings.HasPrefix(stored, changeRequiredPrefix)
	hash := strings.TrimPrefix(stored, changeRequiredPrefix)
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
	if err == nil && !changeRequired && isLegacyDefaultPassword(plain) {
		changeRequired = true
	}
	return changeRequired, err
}

func isLegacyDefaultPassword(plain string) bool {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:]) == legacyDefaultPasswordSHA256
}

// CompareDummy burns the same bcrypt work for unknown usernames to reduce timing differences.
func CompareDummy(plain string) {
	_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(plain))
}

// SessionVersion changes whenever the stored password changes, invalidating older JWTs.
func SessionVersion(stored string) string {
	sum := sha256.Sum256([]byte(stored))
	return hex.EncodeToString(sum[:16])
}
