package security

import (
	"bytes"
	"encoding/hex"
	"strings"
	"testing"
)

func TestKeyCheckRoundTrip(t *testing.T) {
	key := testKey()
	check, err := CreateKeyCheck(key)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyKey(key, check); err != nil {
		t.Fatal(err)
	}
	wrong := bytes.Repeat([]byte{0x24}, 32)
	if err := VerifyKey(wrong, check); err == nil {
		t.Fatal("expected wrong key rejection")
	}
	if err := VerifyKey(key, []byte("malformed")); err == nil {
		t.Fatal("expected malformed check rejection")
	}
}

func TestKeyCheckErrorDoesNotLeakKey(t *testing.T) {
	key := testKey()
	check, err := CreateKeyCheck(key)
	if err != nil {
		t.Fatal(err)
	}
	err = VerifyKey(bytes.Repeat([]byte{0x24}, 32), check)
	if err == nil || strings.Contains(err.Error(), hex.EncodeToString(key)) {
		t.Fatalf("unsafe error: %v", err)
	}
}
