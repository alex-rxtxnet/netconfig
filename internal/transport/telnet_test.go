package transport

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"netconfig/internal/domain"
	"regexp"
	"testing"
	"time"
)

func TestTelnetDialerNegotiatesOptionsBeforeLogin(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	serverError := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverError <- err
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		if _, err = conn.Write([]byte{255, 253, 24}); err != nil {
			serverError <- err
			return
		}
		response := make([]byte, 3)
		if _, err = io.ReadFull(conn, response); err != nil {
			serverError <- err
			return
		}
		if string(response) != string([]byte{255, 251, 24}) {
			serverError <- fmt.Errorf("unexpected negotiation response: %v", response)
			return
		}
		if _, err = conn.Write([]byte{255, 250, 24, 1, 255, 240}); err != nil {
			serverError <- err
			return
		}
		terminal := make([]byte, 11)
		if _, err = io.ReadFull(conn, terminal); err != nil {
			serverError <- err
			return
		}
		if string(terminal) != string(append([]byte{255, 250, 24, 0}, append([]byte("XTERM"), 255, 240)...)) {
			serverError <- fmt.Errorf("unexpected terminal type: %v", terminal)
			return
		}
		if _, err = conn.Write([]byte{255, 253, 31, 255, 251, 1, 255, 251, 3}); err != nil {
			serverError <- err
			return
		}
		sessionOptions := make([]byte, 9)
		if _, err = io.ReadFull(conn, sessionOptions); err != nil {
			serverError <- err
			return
		}
		expectedOptions := []byte{255, 252, 31, 255, 253, 1, 255, 253, 3}
		if string(sessionOptions) != string(expectedOptions) {
			serverError <- fmt.Errorf("unexpected session options: %v", sessionOptions)
			return
		}
		if _, err = io.WriteString(conn, "Login: "); err != nil {
			serverError <- err
			return
		}
		login := make([]byte, len("admin\r\n"))
		if _, err = io.ReadFull(conn, login); err != nil {
			serverError <- err
			return
		}
		if string(login) != "admin\r\n" {
			serverError <- fmt.Errorf("unexpected login: %q", login)
			return
		}
		if _, err = io.WriteString(conn, "Password: "); err != nil {
			serverError <- err
			return
		}
		password := make([]byte, len("secret\r\n"))
		if _, err = io.ReadFull(conn, password); err != nil {
			serverError <- err
			return
		}
		if _, err = io.WriteString(conn, "Please press \"Enter\" to continue!"); err != nil {
			serverError <- err
			return
		}
		enter := make([]byte, 2)
		if _, err = io.ReadFull(conn, enter); err != nil {
			serverError <- err
			return
		}
		if string(enter) != "\r\n" {
			serverError <- fmt.Errorf("expected enter: %q", enter)
			return
		}
		_, err = io.WriteString(conn, "[admin@router] # ")
		serverError <- err
	}()
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	var numericPort int
	if _, err = fmt.Sscanf(port, "%d", &numericPort); err != nil {
		t.Fatal(err)
	}
	session, err := (TelnetDialer{}).Dial(context.Background(), Target{Address: "127.0.0.1", Port: numericPort, Username: "admin", Password: "secret", CLIPrompts: domain.CLIPrompts{Prompt: `#\s*$`}})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if err := <-serverError; err != nil {
		t.Fatal(err)
	}
}

func TestTelnetDialerEnablePasswords(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	serverError := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverError <- err
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		read := func(expected string) error {
			buffer := make([]byte, len(expected))
			if _, err := io.ReadFull(conn, buffer); err != nil {
				return err
			}
			if string(buffer) != expected {
				return fmt.Errorf("expected %q, got %q", expected, buffer)
			}
			return nil
		}
		_, _ = io.WriteString(conn, "Login: ")
		if err := read("admin\r\n"); err != nil {
			serverError <- err
			return
		}
		_, _ = io.WriteString(conn, "Password: ")
		if err := read("secret\r\n"); err != nil {
			serverError <- err
			return
		}
		_, _ = io.WriteString(conn, "Router> ")
		if err := read("enable\r\n"); err != nil {
			serverError <- err
			return
		}
		_, _ = io.WriteString(conn, "Password: ")
		if err := read("bad\r\n"); err != nil {
			serverError <- err
			return
		}
		_, _ = io.WriteString(conn, "% Bad secrets\r\nRouter> ")
		if err := read("enable\r\n"); err != nil {
			serverError <- err
			return
		}
		_, _ = io.WriteString(conn, "Password: ")
		if err := read("good\r\n"); err != nil {
			serverError <- err
			return
		}
		_, _ = io.WriteString(conn, "Router# ")
		if err := read("show run\r\n"); err != nil {
			serverError <- err
			return
		}
		_, err = io.WriteString(conn, "configuration\r\nRouter# ")
		serverError <- err
	}()
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	var numericPort int
	_, _ = fmt.Sscanf(port, "%d", &numericPort)
	target := Target{Address: "127.0.0.1", Port: numericPort, Username: "admin", Password: "secret", EnablePasswords: []string{"bad", "good"}, CLIPrompts: domain.CLIPrompts{Prompt: `[>#]\s*$`}, Enable: domain.EnableConfig{Enabled: true, Command: "enable"}}
	session, err := (TelnetDialer{}).Dial(context.Background(), target)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	output, err := session.Run(context.Background(), "show run")
	if err != nil || string(output) != " configuration\r\nRouter#" {
		t.Fatalf("output=%q err=%v", output, err)
	}
	if err := <-serverError; err != nil {
		t.Fatal(err)
	}
}

func TestTelnetCommandReturnsPartialOutputOnDisconnect(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	session := &telnetSession{conn: client, reader: bufio.NewReader(client), config: cliConfig{prompt: regexp.MustCompile(`> $`)}}
	go func() {
		defer server.Close()
		_, _ = bufio.NewReader(server).ReadString('\n')
		_, _ = io.WriteString(server, "partial configuration\r\n")
	}()
	output, err := session.Run(t.Context(), "export")
	if err == nil {
		t.Fatal("expected disconnect error")
	}
	if ErrorCode(err) != "connection_failed" {
		t.Fatalf("error code=%q err=%v", ErrorCode(err), err)
	}
	if string(output) != "partial configuration\r\n" {
		t.Fatalf("partial output=%q", output)
	}
}

func TestTelnetCommandTimesOutWithoutPrompt(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	session := &telnetSession{conn: client, reader: bufio.NewReader(client), config: cliConfig{prompt: regexp.MustCompile(`> $`)}}
	go func() {
		_, _ = bufio.NewReader(server).ReadString('\n')
		_, _ = io.WriteString(server, "incomplete output\r\n")
		time.Sleep(time.Second)
	}()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel()
	output, err := session.Run(ctx, "export")
	if err == nil || ErrorCode(err) != "timeout" {
		t.Fatalf("expected timeout, output=%q err=%v", output, err)
	}
	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() {
		t.Fatalf("expected network timeout: %v", err)
	}
	if string(output) != "incomplete output\r\n" {
		t.Fatalf("partial output=%q", output)
	}
}
