package password

import "testing"

func TestTemporaryPasswordLifecycle(t *testing.T) {
	temporary, err := GenerateTemporary()
	if err != nil {
		t.Fatalf("GenerateTemporary() error = %v", err)
	}
	if len(temporary) < 20 {
		t.Fatalf("temporary password is too short: %d", len(temporary))
	}

	stored, err := HashTemporary(temporary)
	if err != nil {
		t.Fatalf("HashTemporary() error = %v", err)
	}
	required, err := Verify(stored, temporary)
	if err != nil || !required {
		t.Fatalf("Verify() = required %v, err %v; want true, nil", required, err)
	}
	if _, err := Verify(stored, temporary+"x"); err == nil {
		t.Fatal("wrong password should not verify")
	}

	normal, err := Hash("replacement-password")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	required, err = Verify(normal, "replacement-password")
	if err != nil || required {
		t.Fatalf("normal Verify() = required %v, err %v; want false, nil", required, err)
	}
}

func TestDifferentTemporaryPasswords(t *testing.T) {
	a, err := GenerateTemporary()
	if err != nil {
		t.Fatal(err)
	}
	b, err := GenerateTemporary()
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("two generated temporary passwords must differ")
	}
}

func TestSessionVersionChangesWithStoredHash(t *testing.T) {
	first, err := Hash("first-password")
	if err != nil {
		t.Fatal(err)
	}
	second, err := Hash("second-password")
	if err != nil {
		t.Fatal(err)
	}
	if SessionVersion(first) == SessionVersion(second) {
		t.Fatal("different password hashes must produce different session versions")
	}
}

func TestLegacyDefaultPasswordRequiresChange(t *testing.T) {
	legacy := "123" + "456"
	stored, err := Hash(legacy)
	if err != nil {
		t.Fatal(err)
	}
	required, err := Verify(stored, legacy)
	if err != nil || !required {
		t.Fatalf("legacy default Verify() = required %v, err %v; want true, nil", required, err)
	}
}
