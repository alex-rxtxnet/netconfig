package auth

import (
	"strings"
	"testing"
)

func TestBootstrapPasswordAllowsOnlyDefaultAdmin(t *testing.T) {
	hash, err := HashBootstrapPassword("admin", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyPassword(hash, "admin"); err != nil {
		t.Fatal(err)
	}
	if _, err := HashBootstrapPassword("admin", "short"); err == nil {
		t.Fatal("short non-default bootstrap password accepted")
	}
	if _, err := HashBootstrapPassword("other", "admin"); err == nil {
		t.Fatal("default password accepted for another user")
	}
	if _, err := HashPassword("admin"); err == nil {
		t.Fatal("ordinary password policy bypassed")
	}
}

func TestPasswordUsesArgon2idAndUniqueSalt(t *testing.T) {
	first, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	second, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(first, "$argon2id$") || first == second {
		t.Fatalf("unsafe hashes")
	}
	if strings.Contains(first, "correct horse") {
		t.Fatal("password leaked")
	}
	if err := VerifyPassword(first, "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	if err := VerifyPassword(first, "wrong password"); err == nil {
		t.Fatal("wrong password accepted")
	}
	if err := VerifyPassword("invalid", "password"); err == nil {
		t.Fatal("invalid hash accepted")
	}
}
