package security

import (
	"crypto/subtle"
	"errors"
	"netconfig/internal/secret"
)

const KeyCheckPlaintext = "net-statistics/master-key-check/v1"

var ErrInvalidMasterKey = errors.New("master key does not match this installation")

func CreateKeyCheck(key []byte) ([]byte, error) {
	cipher, err := secret.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.Encrypt([]byte(KeyCheckPlaintext))
}

func VerifyKey(key, check []byte) error {
	cipher, err := secret.NewCipher(key)
	if err != nil {
		return ErrInvalidMasterKey
	}
	plaintext, err := cipher.Decrypt(check)
	if err != nil || subtle.ConstantTimeCompare(plaintext, []byte(KeyCheckPlaintext)) != 1 {
		return ErrInvalidMasterKey
	}
	return nil
}
