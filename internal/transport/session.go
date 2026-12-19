package transport

import (
	"context"
	"fmt"
	"netconfig/internal/domain"
	"time"
)

type Target struct {
	Method          string
	Address         string
	Port            int
	Username        string
	Password        string
	EnablePasswords []string
	Timeout         time.Duration
	CLIPrompts      domain.CLIPrompts
	Enable          domain.EnableConfig
	HostKey         string
	Alternatives    []Target
	JumpHost        *JumpHostTarget
}

type JumpHostTarget struct {
	ID         string
	Name       string
	Address    string
	Port       int
	Username   string
	Password   string
	PrivateKey string
	Passphrase string
	HostKey    string
	Timeout    time.Duration
}

type Session interface {
	Run(ctx context.Context, command string) ([]byte, error)
	Close() error
}

type Dialer interface {
	Dial(ctx context.Context, target Target) (Session, error)
}

type Error struct {
	Code  string
	Op    string
	Stage string
	Err   error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Op, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Op)
}

func (e *Error) Unwrap() error { return e.Err }

func ErrorCode(err error) string {
	if err == nil {
		return ""
	}
	if typed, ok := err.(*Error); ok {
		return typed.Code
	}
	return "command_failed"
}
