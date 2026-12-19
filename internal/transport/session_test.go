package transport

import (
	"context"
	"errors"
	"testing"
)

func TestTypedErrorCode(t *testing.T) {
	err := &Error{Code: "authentication_failed", Op: "test"}
	var typed *Error
	if !errors.As(err, &typed) || typed.Code != "authentication_failed" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestContextDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 1)
	defer cancel()
	<-ctx.Done()
	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatal("expected deadline")
	}
}
