package transport

import (
	"context"
	"errors"
	"net"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

func hostKeyCallback(policy string, callback ssh.HostKeyCallback) (ssh.HostKeyCallback, error) {
	if callback != nil {
		return callback, nil
	}
	if policy == "insecure" {
		return ssh.InsecureIgnoreHostKey(), nil
	}
	return nil, errors.New("host key policy is required")
}

func jumpAuth(config JumpHostTarget) ([]ssh.AuthMethod, error) {
	if config.PrivateKey == "" {
		return []ssh.AuthMethod{ssh.Password(config.Password)}, nil
	}
	var signer ssh.Signer
	var err error
	if config.Passphrase != "" {
		signer, err = ssh.ParsePrivateKeyWithPassphrase([]byte(config.PrivateKey), []byte(config.Passphrase))
	} else {
		signer, err = ssh.ParsePrivateKey([]byte(config.PrivateKey))
	}
	if err != nil {
		return nil, &Error{Code: "jump_private_key_invalid", Op: "parse jump private key", Stage: "jump_auth"}
	}
	return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil
}

type sshHandshakeResult struct {
	conn     ssh.Conn
	channels <-chan ssh.NewChannel
	requests <-chan *ssh.Request
	err      error
}

func newClientConn(ctx context.Context, conn net.Conn, address string, config *ssh.ClientConfig, timeout time.Duration) (ssh.Conn, <-chan ssh.NewChannel, <-chan *ssh.Request, error) {
	deadline := time.Now().Add(DefaultTimeout(timeout))
	if value, ok := ctx.Deadline(); ok && value.Before(deadline) {
		deadline = value
	}
	_ = conn.SetDeadline(deadline)
	done := make(chan sshHandshakeResult, 1)
	go func() {
		clientConn, channels, requests, err := ssh.NewClientConn(conn, address, config)
		done <- sshHandshakeResult{conn: clientConn, channels: channels, requests: requests, err: err}
	}()
	var result sshHandshakeResult
	select {
	case result = <-done:
	case <-ctx.Done():
		_ = conn.Close()
		result = <-done
		if result.err == nil && result.conn != nil {
			_ = result.conn.Close()
		}
		return nil, nil, nil, ctx.Err()
	}
	if result.err != nil {
		return nil, nil, nil, result.err
	}
	_ = conn.SetDeadline(time.Time{})
	return result.conn, result.channels, result.requests, nil
}

func isAuthenticationError(err error) bool {
	message := err.Error()
	return strings.Contains(message, "unable to authenticate") || strings.Contains(message, "no supported methods remain")
}

func isHostKeyError(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "host key") || strings.Contains(message, "knownhosts")
}

func classifyJumpHandshake(err error) error {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return &Error{Code: "jump_timeout", Op: "jump ssh handshake", Stage: "jump_handshake", Err: err}
	}
	if networkErrorCode(err) == "timeout" {
		return &Error{Code: "jump_timeout", Op: "jump ssh handshake", Stage: "jump_handshake", Err: err}
	}
	if isAuthenticationError(err) {
		return &Error{Code: "jump_authentication", Op: "jump ssh authentication", Stage: "jump_auth", Err: err}
	}
	if isHostKeyError(err) {
		return &Error{Code: "jump_host_key_mismatch", Op: "jump host key verification", Stage: "jump_host_key", Err: err}
	}
	return &Error{Code: "jump_handshake", Op: "jump ssh handshake", Stage: "jump_handshake", Err: err}
}

func classifyTargetHandshake(err error) error {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || networkErrorCode(err) == "timeout" {
		return &Error{Code: "target_timeout", Op: "target ssh handshake", Stage: "target_handshake", Err: err}
	}
	if isAuthenticationError(err) {
		return &Error{Code: "target_authentication", Op: "target ssh authentication", Stage: "target_auth", Err: err}
	}
	if isHostKeyError(err) {
		return &Error{Code: "target_host_key_mismatch", Op: "target host key verification", Stage: "target_host_key", Err: err}
	}
	return &Error{Code: "target_handshake", Op: "target ssh handshake", Stage: "target_handshake", Err: err}
}

func (d SSHDialer) dialJump(ctx context.Context, config JumpHostTarget) (*ssh.Client, error) {
	callback, err := hostKeyCallback(config.HostKey, d.JumpHostKeyCallback)
	if err != nil {
		return nil, &Error{Code: "jump_host_key_policy_missing", Op: "jump host", Stage: "jump_host_key", Err: err}
	}
	auth, err := jumpAuth(config)
	if err != nil {
		return nil, err
	}
	address := net.JoinHostPort(config.Address, strconv.Itoa(config.Port))
	conn, err := (&net.Dialer{Timeout: DefaultTimeout(config.Timeout)}).DialContext(ctx, "tcp", address)
	if err != nil {
		code := "jump_connection_failed"
		if networkErrorCode(err) == "timeout" || errors.Is(err, context.Canceled) {
			code = "jump_timeout"
		}
		return nil, &Error{Code: code, Op: "jump dial", Stage: "jump_tcp", Err: err}
	}
	clientConn, channels, requests, err := newClientConn(ctx, conn, address, &ssh.ClientConfig{
		User: config.Username, Auth: auth, HostKeyCallback: callback, Timeout: DefaultTimeout(config.Timeout),
	}, config.Timeout)
	if err != nil {
		_ = conn.Close()
		return nil, classifyJumpHandshake(err)
	}
	return ssh.NewClient(clientConn, channels, requests), nil
}

func (d SSHDialer) dialThroughJump(ctx context.Context, target Target) (net.Conn, *ssh.Client, error) {
	jump, err := d.dialJump(ctx, *target.JumpHost)
	if err != nil {
		return nil, nil, err
	}
	address := net.JoinHostPort(target.Address, strconv.Itoa(target.Port))
	conn, err := jump.DialContext(ctx, "tcp", address)
	if err != nil {
		_ = jump.Close()
		return nil, nil, &Error{Code: "jump_target_unreachable", Op: "direct-tcpip", Stage: "target_channel", Err: err}
	}
	return conn, jump, nil
}

func (d SSHDialer) CheckJumpHost(ctx context.Context, target JumpHostTarget) error {
	client, err := d.dialJump(ctx, target)
	if err != nil {
		return err
	}
	return client.Close()
}
