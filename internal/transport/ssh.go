package transport

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"golang.org/x/crypto/ssh"
	"io"
	"net"
	"netconfig/internal/sanitize"
	"regexp"
	"strings"
	"sync"
	"time"
)

type SSHDialer struct {
	HostKeyCallback     ssh.HostKeyCallback
	JumpHostKeyCallback ssh.HostKeyCallback
}

func (d SSHDialer) Dial(ctx context.Context, target Target) (Session, error) {
	callback, err := hostKeyCallback(target.HostKey, d.HostKeyCallback)
	if err != nil {
		return nil, &Error{Code: "host_key_policy_missing", Op: "ssh", Err: err}
	}
	config := &ssh.ClientConfig{User: target.Username, Auth: []ssh.AuthMethod{ssh.Password(target.Password)}, HostKeyCallback: callback, Timeout: target.Timeout}
	config.Config.KeyExchanges = append(ssh.SupportedAlgorithms().KeyExchanges, "diffie-hellman-group1-sha1")
	config.Config.Ciphers = append(ssh.SupportedAlgorithms().Ciphers, ssh.InsecureAlgorithms().Ciphers...)
	config.HostKeyAlgorithms = append(ssh.SupportedAlgorithms().HostKeys, ssh.InsecureAlgorithms().HostKeys...)
	address := fmt.Sprintf("%s:%d", target.Address, target.Port)
	var conn net.Conn
	var jump *ssh.Client
	if target.Method == "ssh-jump" {
		if target.JumpHost == nil {
			return nil, &Error{Code: "jump_host_required", Op: "ssh-jump", Stage: "jump_config"}
		}
		conn, jump, err = d.dialThroughJump(ctx, target)
	} else {
		dialer := net.Dialer{Timeout: target.Timeout}
		conn, err = dialer.DialContext(ctx, "tcp", address)
	}
	if err != nil {
		if target.Method == "ssh-jump" {
			return nil, err
		}
		return nil, &Error{Code: networkErrorCode(err), Op: "ssh dial", Err: err}
	}
	var clientConn ssh.Conn
	var channels <-chan ssh.NewChannel
	var requests <-chan *ssh.Request
	if target.Method == "ssh-jump" {
		clientConn, channels, requests, err = newClientConn(ctx, conn, address, config, target.Timeout)
	} else {
		clientConn, channels, requests, err = ssh.NewClientConn(conn, address, config)
	}
	if err != nil {
		_ = conn.Close()
		if jump != nil {
			_ = jump.Close()
		}
		if target.Method == "ssh-jump" {
			return nil, classifyTargetHandshake(err)
		}
		return nil, &Error{Code: "ssh_handshake", Op: "ssh", Err: err}
	}
	client := ssh.NewClient(clientConn, channels, requests)
	result := &sshSession{client: client, conn: conn, tunnel: conn, jump: jump}
	if target.CLIPrompts.Prompt != "" || target.Enable.Enabled {
		if err := result.openShell(target); err != nil {
			_ = result.Close()
			return nil, err
		}
	}
	return result, nil
}

type sshSession struct {
	client      *ssh.Client
	conn        net.Conn
	tunnel      net.Conn
	jump        *ssh.Client
	shell       *ssh.Session
	stdin       io.WriteCloser
	reader      *bufio.Reader
	config      cliConfig
	interactive bool
	closeOnce   sync.Once
	closeErr    error
}

func (s *sshSession) openShell(target Target) error {
	config, err := compileCLIPrompts(target.CLIPrompts, target.Enable, "")
	if err != nil {
		return err
	}
	session, err := s.client.NewSession()
	if err != nil {
		return &Error{Code: "ssh_session", Op: "ssh shell", Err: err}
	}
	stdin, err := session.StdinPipe()
	if err != nil {
		session.Close()
		return err
	}
	stdout, err := session.StdoutPipe()
	if err != nil {
		session.Close()
		return err
	}
	session.Stderr = session.Stdout
	if err := session.RequestPty("xterm", 40, 120, ssh.TerminalModes{}); err != nil {
		session.Close()
		return err
	}
	if err := session.Shell(); err != nil {
		session.Close()
		return err
	}
	s.shell, s.stdin, s.reader, s.config, s.interactive = session, stdin, bufio.NewReader(stdout), config, true
	_ = s.conn.SetDeadline(time.Now().Add(DefaultTimeout(target.Timeout)))
	continued := false
	output, err := bufferReader(s.reader)(func(output []byte) bool {
		if !continued && config.continueScreen.Match(output) {
			continued = true
			_ = writerLine(s.stdin)("\r\n")
		}
		return config.prompt.Match(output)
	})
	if err != nil {
		return &Error{Code: "prompt", Op: "ssh shell", Err: err}
	}
	return cliEnable(bufferReader(s.reader), writerLine(s.stdin), config, config.prompt.FindString(string(output)), target.EnablePasswords)
}

func (s *sshSession) Run(ctx context.Context, command string) ([]byte, error) {
	if s.interactive {
		deadline := time.Now().Add(30 * time.Second)
		if value, ok := ctx.Deadline(); ok {
			deadline = value
		}
		_ = s.conn.SetDeadline(deadline)
		if _, err := io.WriteString(s.stdin, command+"\r\n"); err != nil {
			return nil, err
		}
		output, err := bufferReader(s.reader)(func(output []byte) bool { return commandOutputMatcher(output, command, s.config.prompt) })
		if err != nil {
			return nil, &Error{Code: networkErrorCode(err), Op: "ssh shell command", Err: err}
		}
		return cleanInteractiveOutput(output, command, s.config.prompt), nil
	}
	session, err := s.client.NewSession()
	if err != nil {
		return nil, &Error{Code: "ssh_session", Op: command, Err: err}
	}
	defer session.Close()
	done := make(chan struct{})
	var output []byte
	var runErr error
	go func() {
		output, runErr = session.CombinedOutput(command)
		close(done)
	}()
	select {
	case <-done:
		if runErr != nil {
			return output, &Error{Code: "command_failed", Op: "ssh command", Err: runErr}
		}
		return output, nil
	case <-ctx.Done():
		session.Close()
		<-done
		return nil, &Error{Code: "timeout", Op: "ssh command", Err: ctx.Err()}
	}
}

func (s *sshSession) Close() error {
	s.closeOnce.Do(func() {
		if s.shell != nil {
			_ = s.shell.Close()
		}
		s.closeErr = s.client.Close()
		if s.tunnel != nil {
			_ = s.tunnel.Close()
		}
		if s.jump != nil {
			_ = s.jump.Close()
		}
	})
	return s.closeErr
}

func cleanInteractiveOutput(output []byte, command string, prompt *regexp.Regexp) []byte {
	cleaned := string(sanitize.Clean(output))
	echo := command + "\n"
	if index := strings.LastIndex(cleaned, echo); index >= 0 {
		lineStart := strings.LastIndex(cleaned[:index], "\n") + 1
		prefix := strings.TrimSpace(cleaned[lineStart:index])
		if prefix == "" || strings.ContainsAny(prefix, ">#$") {
			cleaned = cleaned[index+len(echo):]
		}
	}
	if trailing := prompt.FindString(cleaned); trailing != "" {
		index := strings.LastIndex(cleaned, trailing)
		lineStart := strings.LastIndex(cleaned[:index], "\n") + 1
		cleaned = cleaned[:lineStart]
	}
	return []byte(strings.TrimSpace(cleaned))
}

func networkErrorCode(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "timeout"
	}
	return "connection_failed"
}

func FixedHostKey(key ssh.PublicKey) ssh.HostKeyCallback {
	return func(_ string, _ net.Addr, remote ssh.PublicKey) error {
		if string(remote.Marshal()) != string(key.Marshal()) {
			return fmt.Errorf("host key mismatch")
		}
		return nil
	}
}

func DefaultTimeout(value time.Duration) time.Duration {
	if value <= 0 {
		return 20 * time.Second
	}
	return value
}
