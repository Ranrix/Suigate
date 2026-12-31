package util

import (
	"encoding/base64"
	"testing"
)

func TestProviderCredentialKeyComesOnlyFromEnvironment(t *testing.T) {
	t.Setenv("PROVIDER_CREDENTIAL_KEY", "")
	if _, _, err := EncryptProviderCredential("credential"); err == nil {
		t.Fatal("encryption must fail when PROVIDER_CREDENTIAL_KEY is missing")
	}

	t.Setenv("PROVIDER_CREDENTIAL_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	ciphertext, nonce, err := EncryptProviderCredential("credential")
	if err != nil {
		t.Fatalf("encryption with environment key failed: %v", err)
	}
	plaintext, err := DecryptProviderCredential(ciphertext, nonce)
	if err != nil || plaintext != "credential" {
		t.Fatalf("decryption result mismatch: %q, %v", plaintext, err)
	}
}
