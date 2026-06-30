package security

import "testing"

func TestEncryptDecryptRoundTrip(t *testing.T) {
	key := "test-encryption-key-32-bytes-xx"
	plain := "postgres-secret"
	enc, err := EncryptSecret(key, plain)
	if err != nil {
		t.Fatal(err)
	}
	if enc == plain {
		t.Fatal("expected ciphertext")
	}
	out, err := DecryptSecret(key, enc)
	if err != nil {
		t.Fatal(err)
	}
	if out != plain {
		t.Fatalf("got %q want %q", out, plain)
	}
}

func TestPlainDevMode(t *testing.T) {
	enc, err := EncryptSecret("", "dev-pass")
	if err != nil {
		t.Fatal(err)
	}
	out, err := DecryptSecret("", enc)
	if err != nil || out != "dev-pass" {
		t.Fatalf("plain dev mode failed: %v %q", err, out)
	}
}
