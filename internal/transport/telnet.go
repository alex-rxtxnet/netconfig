package transport

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"time"
)

type TelnetDialer struct {
	Prompt string
}

func (d TelnetDialer) Dial(ctx context.Context, target Target) (Session, error) {
	deadline := time.Now().Add(DefaultTimeout(target.Timeout))
	config, err := compileCLIPrompts(target.CLIPrompts, target.Enable, d.Prompt)
	if err != nil {
		return nil, err
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", fmt.Sprintf("%s:%d", target.Address, target.Port))
	if err != nil {
		return nil, &Error{Code: networkErrorCode(err), Op: "telnet dial", Err: err}
	}
	session := &telnetSession{conn: conn, reader: bufio.NewReader(conn), config: config}
	_ = conn.SetDeadline(deadline)
	initialPrompt, err := cliAuthenticate(session.readMatching, writerLine(conn), config, target.Username, target.Password)
	if err == nil {
		err = cliEnable(session.readMatching, writerLine(conn), config, initialPrompt, target.EnablePasswords)
	}
	if err != nil {
		conn.Close()
		return nil, err
	}
	return session, nil
}

type telnetSession struct {
	conn   net.Conn
	reader *bufio.Reader
	config cliConfig
}

func (s *telnetSession) Run(ctx context.Context, command string) ([]byte, error) {
	deadline := time.Now().Add(30 * time.Second)
	if value, ok := ctx.Deadline(); ok {
		deadline = value
	}
	if err := s.conn.SetDeadline(deadline); err != nil {
		return nil, err
	}
	if _, err := io.WriteString(s.conn, command+"\r\n"); err != nil {
		return nil, err
	}
	output, err := s.readMatching(s.config.prompt.Match)
	if err != nil {
		return output, &Error{Code: networkErrorCode(err), Op: "telnet command", Err: err}
	}
	return output, nil
}

func (s *telnetSession) readUntil(tokens ...[]byte) ([]byte, error) {
	return s.readMatching(func(output []byte) bool {
		for _, token := range tokens {
			if len(output) >= len(token) && string(output[len(output)-len(token):]) == string(token) {
				return true
			}
		}
		return false
	})
}

func (s *telnetSession) readMatching(match func([]byte) bool) ([]byte, error) {
	var output []byte
	for {
		value, err := s.reader.ReadByte()
		if err != nil {
			return output, err
		}
		if value == 255 {
			value, err = s.negotiate()
			if err != nil {
				return output, err
			}
			if value == 0 {
				continue
			}
		}
		output = append(output, value)
		if match(output) {
			return output, nil
		}
	}
}

func (s *telnetSession) negotiate() (byte, error) {
	command, err := s.reader.ReadByte()
	if err != nil {
		return 0, err
	}
	if command == 255 {
		return 255, nil
	}
	if command == 250 {
		option, readErr := s.reader.ReadByte()
		if readErr != nil {
			return 0, readErr
		}
		previous := byte(0)
		terminalTypeRequested := false
		for {
			value, readErr := s.reader.ReadByte()
			if readErr != nil {
				return 0, readErr
			}
			if previous == 0 && value == 1 {
				terminalTypeRequested = true
			}
			if previous == 255 && value == 240 {
				if option == 24 && terminalTypeRequested {
					_, err = s.conn.Write(append([]byte{255, 250, 24, 0}, append([]byte("XTERM"), 255, 240)...))
					return 0, err
				}
				return 0, nil
			}
			previous = value
		}
	}
	if command >= 251 && command <= 254 {
		option, readErr := s.reader.ReadByte()
		if readErr != nil {
			return 0, readErr
		}
		response := byte(254)
		if command == 253 {
			response = 252
			if option == 24 {
				response = 251
			}
		} else if command == 251 {
			response = 254
			if option == 1 || option == 3 {
				response = 253
			}
		} else {
			return 0, nil
		}
		_, err = s.conn.Write([]byte{255, response, option})
		return 0, err
	}
	return 0, nil
}

func (s *telnetSession) Close() error { return s.conn.Close() }
