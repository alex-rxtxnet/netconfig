package transport

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

type jumpTestServer struct {
	listener      net.Listener
	config        *ssh.ServerConfig
	authorizedKey ssh.PublicKey
	mu            sync.Mutex
	accepted      int
	closed        int
}

func startJumpTestServer(t *testing.T, targetAddress string, rejectChannel bool) *jumpTestServer {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	server := &jumpTestServer{listener: listener}
	server.config = &ssh.ServerConfig{
		PasswordCallback: func(conn ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			if conn.User() == "jump" && string(password) == "jump-secret" {
				return nil, nil
			}
			return nil, fmt.Errorf("access denied")
		},
		PublicKeyCallback: func(conn ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if conn.User() == "jump" && server.authorizedKey != nil && string(key.Marshal()) == string(server.authorizedKey.Marshal()) {
				return nil, nil
			}
			return nil, fmt.Errorf("access denied")
		},
	}
	server.config.AddHostKey(signer)
	t.Cleanup(func() { _ = listener.Close() })
	go server.serve(targetAddress, rejectChannel)
	return server
}

func (s *jumpTestServer) serve(targetAddress string, rejectChannel bool) {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		s.accepted++
		s.mu.Unlock()
		go func() {
			serverConn, channels, requests, err := ssh.NewServerConn(conn, s.config)
			if err != nil {
				_ = conn.Close()
				s.mu.Lock()
				s.closed++
				s.mu.Unlock()
				return
			}
			defer serverConn.Close()
			go ssh.DiscardRequests(requests)
			for newChannel := range channels {
				if newChannel.ChannelType() != "direct-tcpip" || rejectChannel {
					_ = newChannel.Reject(ssh.Prohibited, "forwarding denied")
					continue
				}
				channel, channelRequests, err := newChannel.Accept()
				if err != nil {
					return
				}
				remote, err := net.Dial("tcp", targetAddress)
				if err != nil {
					_ = channel.Close()
					continue
				}
				go ssh.DiscardRequests(channelRequests)
				go func() {
					defer channel.Close()
					defer remote.Close()
					_, _ = io.Copy(channel, remote)
				}()
				go func() {
					defer channel.Close()
					defer remote.Close()
					_, _ = io.Copy(remote, channel)
				}()
			}
			s.mu.Lock()
			s.closed++
			s.mu.Unlock()
		}()
	}
}

func (s *jumpTestServer) port() int {
	return s.listener.Addr().(*net.TCPAddr).Port
}

func jumpTarget(targetPort, jumpPort int, jumpPassword string) Target {
	return Target{
		Method: "ssh-jump", Address: "127.0.0.1", Port: targetPort,
		Username: "admin", Password: "secret", HostKey: "insecure", Timeout: 5 * time.Second,
		JumpHost: &JumpHostTarget{ID: "lab-jump", Name: "Lab", Address: "127.0.0.1", Port: jumpPort,
			Username: "jump", Password: jumpPassword, HostKey: "insecure", Timeout: 5 * time.Second},
	}
}

func TestSSHJumpExec(t *testing.T) {
	targetPort := startSSHTestServer(t, false)
	jump := startJumpTestServer(t, fmt.Sprintf("127.0.0.1:%d", targetPort), false)
	session, err := (SSHDialer{}).Dial(t.Context(), jumpTarget(targetPort, jump.port(), "jump-secret"))
	if err != nil {
		t.Fatal(err)
	}
	output, err := session.Run(t.Context(), "show run")
	if err != nil || string(output) != "exec:show run" {
		t.Fatalf("output=%q err=%v", output, err)
	}
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}
}

func jumpPrivateKey(t *testing.T, name string) (string, ssh.PublicKey) {
	t.Helper()
	pem, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.ParsePrivateKey(pem)
	if err != nil {
		if signer, err = ssh.ParsePrivateKeyWithPassphrase(pem, []byte("key-passphrase")); err != nil {
			t.Fatal(err)
		}
	}
	return string(pem), signer.PublicKey()
}

func TestSSHJumpRejectsWrongJumpPasswordWithoutLeakingIt(t *testing.T) {
	targetPort := startSSHTestServer(t, false)
	jump := startJumpTestServer(t, fmt.Sprintf("127.0.0.1:%d", targetPort), false)
	_, err := (SSHDialer{}).Dial(t.Context(), jumpTarget(targetPort, jump.port(), "wrong-jump-secret"))
	if ErrorCode(err) != "jump_authentication" {
		t.Fatalf("err=%v", err)
	}
	if strings.Contains(err.Error(), "wrong-jump-secret") {
		t.Fatal("jump password leaked")
	}
	var typed *Error
	if !errors.As(err, &typed) || typed.Stage != "jump_auth" {
		t.Fatalf("typed=%+v", typed)
	}
}

func TestSSHJumpPrivateKeys(t *testing.T) {
	for _, test := range []struct {
		name       string
		filename   string
		passphrase string
	}{
		{name: "plain", filename: "jump_test_key.pem"},
		{name: "encrypted", filename: "jump_test_key_encrypted.pem", passphrase: "key-passphrase"},
	} {
		t.Run(test.name, func(t *testing.T) {
			privateKey, publicKey := jumpPrivateKey(t, test.filename)
			jump := startJumpTestServer(t, "", true)
			jump.authorizedKey = publicKey
			target := jumpTarget(22, jump.port(), "")
			target.JumpHost.PrivateKey = privateKey
			target.JumpHost.Passphrase = test.passphrase
			if err := (SSHDialer{}).CheckJumpHost(t.Context(), *target.JumpHost); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSSHJumpRejectsWrongKeyPassphraseWithoutLeakingSecrets(t *testing.T) {
	privateKey, _ := jumpPrivateKey(t, "jump_test_key_encrypted.pem")
	target := JumpHostTarget{Address: "127.0.0.1", Port: 22, Username: "jump", PrivateKey: privateKey, Passphrase: "wrong-key-passphrase", HostKey: "insecure", Timeout: time.Second}
	err := (SSHDialer{}).CheckJumpHost(t.Context(), target)
	if ErrorCode(err) != "jump_private_key_invalid" {
		t.Fatalf("err=%v", err)
	}
	if strings.Contains(err.Error(), "wrong-key-passphrase") || strings.Contains(err.Error(), "PRIVATE KEY") {
		t.Fatal("key material leaked")
	}
}

func TestSSHJumpRejectsDirectTCPIP(t *testing.T) {
	targetPort := startSSHTestServer(t, false)
	jump := startJumpTestServer(t, fmt.Sprintf("127.0.0.1:%d", targetPort), true)
	_, err := (SSHDialer{}).Dial(t.Context(), jumpTarget(targetPort, jump.port(), "jump-secret"))
	var typed *Error
	if ErrorCode(err) != "jump_target_unreachable" || !errors.As(err, &typed) || typed.Stage != "target_channel" {
		t.Fatalf("err=%v typed=%+v", err, typed)
	}
}

func TestSSHJumpRejectsWrongTargetPassword(t *testing.T) {
	targetPort := startSSHTestServer(t, false)
	jump := startJumpTestServer(t, fmt.Sprintf("127.0.0.1:%d", targetPort), false)
	target := jumpTarget(targetPort, jump.port(), "jump-secret")
	target.Password = "wrong-target-secret"
	_, err := (SSHDialer{}).Dial(t.Context(), target)
	var typed *Error
	if ErrorCode(err) != "target_authentication" || !errors.As(err, &typed) || typed.Stage != "target_auth" {
		t.Fatalf("err=%v typed=%+v", err, typed)
	}
	if strings.Contains(err.Error(), target.Password) {
		t.Fatal("target password leaked")
	}
}

func TestSSHJumpClosedTCPPort(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	target := JumpHostTarget{Address: "127.0.0.1", Port: port, Username: "jump", Password: "jump-secret", HostKey: "insecure", Timeout: time.Second}
	err = (SSHDialer{}).CheckJumpHost(t.Context(), target)
	var typed *Error
	if ErrorCode(err) != "jump_connection_failed" || !errors.As(err, &typed) || typed.Stage != "jump_tcp" {
		t.Fatalf("err=%v typed=%+v", err, typed)
	}
}

func TestSSHJumpHandshakeHonorsContext(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	accepted := make(chan net.Conn, 1)
	go func() {
		conn, err := listener.Accept()
		if err == nil {
			accepted <- conn
		}
	}()
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	target := JumpHostTarget{Address: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port, Username: "jump", Password: "jump-secret", HostKey: "insecure", Timeout: 5 * time.Second}
	started := time.Now()
	err = (SSHDialer{}).CheckJumpHost(ctx, target)
	if err == nil || time.Since(started) > time.Second {
		t.Fatalf("handshake did not honor context: %v", err)
	}
	var typed *Error
	if ErrorCode(err) != "jump_timeout" || !errors.As(err, &typed) || typed.Stage != "jump_handshake" {
		t.Fatalf("err=%v typed=%+v", err, typed)
	}
	select {
	case conn := <-accepted:
		_ = conn.Close()
	default:
	}
}

func TestSSHJumpRejectsHostKeyMismatch(t *testing.T) {
	jump := startJumpTestServer(t, "", true)
	target := JumpHostTarget{Address: "127.0.0.1", Port: jump.port(), Username: "jump", Password: "jump-secret", HostKey: "strict", Timeout: time.Second}
	dialer := SSHDialer{JumpHostKeyCallback: func(string, net.Addr, ssh.PublicKey) error { return errors.New("host key mismatch") }}
	err := dialer.CheckJumpHost(t.Context(), target)
	var typed *Error
	if ErrorCode(err) != "jump_host_key_mismatch" || !errors.As(err, &typed) || typed.Stage != "jump_host_key" {
		t.Fatalf("err=%v typed=%+v", err, typed)
	}
}

func TestSSHJumpExecClosesJumpConnection(t *testing.T) {
	targetPort := startSSHTestServer(t, false)
	jump := startJumpTestServer(t, fmt.Sprintf("127.0.0.1:%d", targetPort), false)
	session, err := (SSHDialer{}).Dial(t.Context(), jumpTarget(targetPort, jump.port(), "jump-secret"))
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for {
		jump.mu.Lock()
		accepted, closed := jump.accepted, jump.closed
		jump.mu.Unlock()
		if accepted == 1 && closed == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("connections not closed: accepted=%d closed=%d", accepted, closed)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
