package authtotp

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"netconfig/internal/domain"
	"netconfig/internal/secret"
	"netconfig/internal/store"
)

type FakeClock struct{ current time.Time }

func NewFakeClock(now time.Time) *FakeClock { return &FakeClock{current: now} }
func (c *FakeClock) Now() time.Time         { return c.current }

func newTestService(t *testing.T) (*Service, *FakeClock) {
	t.Helper()
	db, err := store.Open(context.Background(), fmt.Sprintf("file:totp-%s?mode=memory&cache=shared", t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.NewCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	clock := NewFakeClock(time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC))
	return NewService(store.NewExternalAuthRepository(db, cipher), cipher, clock), clock
}

func TestEnrolmentValidCodeAndReplay(t *testing.T) {
	service, clock := newTestService(t)
	principal := Principal{ID: "identity-1", Username: "user", Role: domain.RoleViewer, Source: domain.AuthSourceLDAP}
	begin, err := service.Begin(context.Background(), principal)
	if err != nil {
		t.Fatal(err)
	}
	if !begin.EnrollmentRequired || begin.Secret == "" || begin.QRCode == "" {
		t.Fatalf("enrolment = %+v", begin)
	}
	code, err := totp.GenerateCode(begin.Secret, clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	verified, err := service.Verify(context.Background(), begin.Token, code)
	if err != nil || verified.ID != principal.ID {
		t.Fatalf("verify = %+v %v", verified, err)
	}
	if _, err := service.Verify(context.Background(), begin.Token, code); !errors.Is(err, ErrChallengeConsumed) {
		t.Fatalf("replay: %v", err)
	}
	second, err := service.Begin(context.Background(), principal)
	if err != nil || second.EnrollmentRequired || second.QRCode != "" {
		t.Fatalf("second enrolment = %+v %v", second, err)
	}
}

func TestChallengeExpiresAndLimitsAttempts(t *testing.T) {
	service, clock := newTestService(t)
	principal := Principal{ID: "identity-2", Username: "user", Role: domain.RoleViewer, Source: domain.AuthSourceLDAP}
	begin, err := service.Begin(context.Background(), principal)
	if err != nil {
		t.Fatal(err)
	}
	valid, _ := totp.GenerateCode(begin.Secret, clock.Now())
	wrong := "000000"
	if wrong == valid {
		wrong = "111111"
	}
	for i := 0; i < 5; i++ {
		if _, err := service.Verify(context.Background(), begin.Token, wrong); !errors.Is(err, ErrInvalidCode) {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	if _, err := service.Verify(context.Background(), begin.Token, valid); !errors.Is(err, ErrChallengeConsumed) {
		t.Fatalf("expected consumed challenge: %v", err)
	}
	other, err := service.Begin(context.Background(), principal)
	if err != nil {
		t.Fatal(err)
	}
	clock.current = clock.current.Add(5*time.Minute + time.Second)
	if _, err := service.Verify(context.Background(), other.Token, valid); !errors.Is(err, ErrChallengeExpired) {
		t.Fatalf("expiry: %v", err)
	}
}
