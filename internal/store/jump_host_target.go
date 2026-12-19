package store

import (
	"context"
	"time"

	"netconfig/internal/transport"
)

func (r *JumpHostRepository) JumpHostTarget(ctx context.Context, id string) (transport.JumpHostTarget, error) {
	var model JumpHostModel
	if err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error; err != nil {
		return transport.JumpHostTarget{}, err
	}
	decrypt := func(value []byte) (string, error) {
		if len(value) == 0 {
			return "", nil
		}
		decoded, err := r.cipher.Decrypt(value)
		return string(decoded), err
	}
	password, err := decrypt(model.PasswordCiphertext)
	if err != nil {
		return transport.JumpHostTarget{}, err
	}
	privateKey, err := decrypt(model.PrivateKeyCiphertext)
	if err != nil {
		return transport.JumpHostTarget{}, err
	}
	passphrase, err := decrypt(model.PassphraseCiphertext)
	if err != nil {
		return transport.JumpHostTarget{}, err
	}
	return transport.JumpHostTarget{
		ID: model.ID, Name: model.Name, Address: model.Address, Port: model.Port,
		Username: model.Username, Password: password, PrivateKey: privateKey,
		Passphrase: passphrase, HostKey: model.HostKeyPolicy,
		Timeout: time.Duration(model.TimeoutSeconds) * time.Second,
	}, nil
}
