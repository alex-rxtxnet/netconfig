package transport

import (
	"context"
	"fmt"
)

type MultiDialer struct {
	SSH    SSHDialer
	Telnet TelnetDialer
}

func (d MultiDialer) Dial(ctx context.Context, target Target) (Session, error) {
	switch target.Method {
	case "ssh", "ssh-jump":
		return d.SSH.Dial(ctx, target)
	case "telnet":
		return d.Telnet.Dial(ctx, target)
	default:
		return nil, &Error{Code: "unsupported_transport", Op: fmt.Sprintf("method %q", target.Method)}
	}
}
