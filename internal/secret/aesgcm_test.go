package secret

import (
	"bytes"
	"testing"
)

func TestCipherRoundTripAndRandomNonce(t *testing.T) {
	cipher, err := NewCipher(bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	first, err := cipher.Encrypt([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := cipher.Encrypt([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(first, second) || bytes.Contains(first, []byte("secret")) {
		t.Fatal("unsafe encryption")
	}
	plain, err := cipher.Decrypt(first)
	if err != nil || string(plain) != "secret" {
		t.Fatalf("round trip failed: %q %v", plain, err)
	}
}

func TestCipherRejectsInvalidKey(t *testing.T) {
	if _, err := NewCipher([]byte("short")); err == nil {
		t.Fatal("expected key size error")
	}
}
