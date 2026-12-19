package authtotp

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"image/png"
	"time"

	"github.com/google/uuid"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"netconfig/internal/domain"
	"netconfig/internal/secret"
	"netconfig/internal/store"
)

var (
	ErrInvalidCode       = store.ErrInvalidTOTPCode
	ErrChallengeConsumed = store.ErrChallengeConsumed
	ErrChallengeExpired  = store.ErrChallengeExpired
	ErrChallengeNotFound = store.ErrChallengeNotFound
)

type Principal struct {
	ID       string
	Username string
	Role     domain.Role
	Source   domain.AuthSource
}

type BeginResult struct {
	Token              string
	EnrollmentRequired bool
	Secret             string
	ProvisioningURI    string
	QRCode             string
}

type Clock interface{ Now() time.Time }
type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

type Service struct {
	repo   *store.ExternalAuthRepository
	cipher *secret.Cipher
	clock  Clock
}

func NewService(repo *store.ExternalAuthRepository, cipher *secret.Cipher, clock Clock) *Service {
	if clock == nil {
		clock = realClock{}
	}
	return &Service{repo: repo, cipher: cipher, clock: clock}
}

func (s *Service) Begin(ctx context.Context, principal Principal) (BeginResult, error) {
	identity, err := s.repo.IdentityByID(ctx, principal.ID, true)
	if store.IsNotFound(err) {
		identity = domain.ExternalIdentity{ID: principal.ID, ProviderID: string(principal.Source), Username: principal.Username, Source: principal.Source, Role: principal.Role, CreatedAt: s.clock.Now().UTC()}
	} else if err != nil {
		return BeginResult{}, err
	}
	if identity.ProviderID == "" {
		identity.ProviderID = string(principal.Source)
	}
	identity.Username = principal.Username
	identity.Source = principal.Source
	identity.Role = principal.Role
	result := BeginResult{}
	if identity.TOTPSecret == "" {
		key, err := totp.Generate(totp.GenerateOpts{Issuer: "NetConfig", AccountName: principal.Username, Period: 30, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
		if err != nil {
			return BeginResult{}, err
		}
		identity.TOTPSecret = key.Secret()
		identity.TOTPEnrolled = false
		result.EnrollmentRequired = true
		result.Secret = key.Secret()
		result.ProvisioningURI = key.URL()
		image, err := key.Image(256, 256)
		if err != nil {
			return BeginResult{}, err
		}
		var buffer bytes.Buffer
		if err := png.Encode(&buffer, image); err != nil {
			return BeginResult{}, err
		}
		result.QRCode = "data:image/png;base64," + base64.StdEncoding.EncodeToString(buffer.Bytes())
	}
	if err := s.repo.SaveIdentity(ctx, identity); err != nil {
		return BeginResult{}, err
	}
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return BeginResult{}, err
	}
	result.Token = base64.RawURLEncoding.EncodeToString(random)
	hash := sha256.Sum256([]byte(result.Token))
	now := s.clock.Now().UTC()
	challenge := domain.TOTPChallenge{ID: uuid.NewString(), TokenHash: hex.EncodeToString(hash[:]), IdentityID: identity.ID, Source: principal.Source, Username: principal.Username, Role: principal.Role, ExpiresAt: now.Add(5 * time.Minute), CreatedAt: now}
	if err := s.repo.CreateChallenge(ctx, challenge); err != nil {
		return BeginResult{}, err
	}
	return result, nil
}

func (s *Service) Verify(ctx context.Context, token, code string) (Principal, error) {
	hash := sha256.Sum256([]byte(token))
	challenge, err := s.repo.ConsumeTOTPChallenge(ctx, hex.EncodeToString(hash[:]), s.clock.Now().UTC(), func(identity domain.ExternalIdentity) bool {
		valid, _ := totp.ValidateCustom(code, identity.TOTPSecret, s.clock.Now(), totp.ValidateOpts{Period: 30, Skew: 1, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
		return valid
	})
	if err != nil {
		return Principal{}, err
	}
	return Principal{ID: challenge.IdentityID, Username: challenge.Username, Role: challenge.Role, Source: challenge.Source}, nil
}

func (s *Service) Reset(ctx context.Context, identityID string) error {
	return s.repo.ResetTOTP(ctx, identityID)
}

func IsInvalid(err error) bool {
	return errors.Is(err, ErrInvalidCode) || errors.Is(err, ErrChallengeConsumed) || errors.Is(err, ErrChallengeExpired) || errors.Is(err, ErrChallengeNotFound)
}
