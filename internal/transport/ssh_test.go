package transport

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"netconfig/internal/domain"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func startSSHTestServer(t *testing.T, interactive bool, legacyKex ...bool) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	var key any
	if len(legacyKex) > 0 && legacyKex[0] {
		key, err = rsa.GenerateKey(rand.Reader, 2048)
	} else {
		_, key, err = ed25519.GenerateKey(rand.Reader)
	}
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{PasswordCallback: func(conn ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
		if conn.User() == "admin" && string(password) == "secret" {
			return nil, nil
		}
		return nil, fmt.Errorf("access denied")
	}}
	if len(legacyKex) > 0 && legacyKex[0] {
		config.Config.KeyExchanges = []string{"diffie-hellman-group1-sha1"}
		config.Config.Ciphers = []string{"aes128-cbc", "3des-cbc", "aes192-cbc", "aes256-cbc"}
	}
	config.AddHostKey(signer)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		serverConn, channels, requests, err := ssh.NewServerConn(conn, config)
		if err != nil {
			return
		}
		defer serverConn.Close()
		go ssh.DiscardRequests(requests)
		for newChannel := range channels {
			channel, channelRequests, err := newChannel.Accept()
			if err != nil {
				return
			}
			go func() {
				defer channel.Close()
				for request := range channelRequests {
					switch request.Type {
					case "pty-req":
						_ = request.Reply(true, nil)
					case "shell":
						_ = request.Reply(interactive, nil)
						if interactive {
							serveSSHShell(channel)
							return
						}
					case "exec":
						_ = request.Reply(!interactive, nil)
						if !interactive && len(request.Payload) >= 4 {
							length := int(binary.BigEndian.Uint32(request.Payload[:4]))
							if len(request.Payload) >= 4+length {
								_, _ = io.WriteString(channel, "exec:"+string(request.Payload[4:4+length]))
							}
						}
						_, _ = channel.SendRequest("exit-status", false, []byte{0, 0, 0, 0})
						return
					default:
						_ = request.Reply(false, nil)
					}
				}
			}()
		}
	}()
	return listener.Addr().(*net.TCPAddr).Port
}

func serveSSHShell(channel ssh.Channel) {
	_, _ = io.WriteString(channel, "Router> ")
	reader := bufio.NewReader(channel)
	enableAttempts := 0
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		switch line {
		case "enable\r\n":
			enableAttempts++
			_, _ = io.WriteString(channel, "Password: ")
			password, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			if enableAttempts == 1 && password == "bad\r\n" {
				_, _ = io.WriteString(channel, "% Bad secrets\r\nRouter> ")
				continue
			}
			if enableAttempts == 2 && password == "good\r\n" {
				_, _ = io.WriteString(channel, "Router# ")
				continue
			}
			return
		case "show run\r\n":
			_, _ = io.WriteString(channel, "shell:show run\r\nRouter# ")
			return
		case "export compact\r\n":
			_, _ = io.WriteString(channel, " \r\nRouter> export compact\r\n# router configuration\r\nRouter> ")
			return
		default:
			return
		}
	}
}

func TestSSHExecWithoutPrompts(t *testing.T) {
	port := startSSHTestServer(t, false)
	session, err := (SSHDialer{}).Dial(context.Background(), Target{Address: "127.0.0.1", Port: port, Username: "admin", Password: "secret", HostKey: "insecure", Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	output, err := session.Run(context.Background(), "show run")
	if err != nil || string(output) != "exec:show run" {
		t.Fatalf("output=%q err=%v", output, err)
	}
}

func TestSSHSupportsLegacyGroup1KeyExchange(t *testing.T) {
	port := startSSHTestServer(t, false, true)
	session, err := (SSHDialer{}).Dial(t.Context(), Target{Address: "127.0.0.1", Port: port, Username: "admin", Password: "secret", HostKey: "insecure", Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	output, err := session.Run(t.Context(), "show run")
	if err != nil || string(output) != "exec:show run" {
		t.Fatalf("output=%q err=%v", output, err)
	}
}

func TestSSHInteractiveIgnoresPromptBeforeCommandEcho(t *testing.T) {
	port := startSSHTestServer(t, true)
	target := Target{Address: "127.0.0.1", Port: port, Username: "admin", Password: "secret", HostKey: "insecure", Timeout: 5 * time.Second, CLIPrompts: domain.CLIPrompts{Prompt: `Router> $`}}
	session, err := (SSHDialer{}).Dial(context.Background(), target)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	output, err := session.Run(context.Background(), "export compact")
	if err != nil {
		t.Fatal(err)
	}
	if string(output) != "# router configuration" {
		t.Fatalf("output=%q; want only command data without echo or prompt", output)
	}
}

func TestSSHInteractiveEnable(t *testing.T) {
	port := startSSHTestServer(t, true)
	target := Target{Address: "127.0.0.1", Port: port, Username: "admin", Password: "secret", EnablePasswords: []string{"bad", "good"}, HostKey: "insecure", Timeout: 5 * time.Second, CLIPrompts: domain.CLIPrompts{Prompt: `[>#]\s*$`}, Enable: domain.EnableConfig{Enabled: true, Command: "enable"}}
	session, err := (SSHDialer{}).Dial(context.Background(), target)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	output, err := session.Run(context.Background(), "show run")
	if err != nil || string(output) != "shell:show run" {
		t.Fatalf("output=%q err=%v", output, err)
	}
}
