package collector

import (
	"context"
	"errors"
	"netconfig/internal/domain"
	"netconfig/internal/profile"
	"netconfig/internal/transport"
	"time"
)

type Collector struct{ Dialer transport.Dialer }

func (c *Collector) dial(ctx context.Context, selected *transport.Target) (transport.Session, []domain.ConnectionAttempt, error) {
	candidates := append([]transport.Target{*selected}, selected.Alternatives...)
	attempts := make([]domain.ConnectionAttempt, 0, len(candidates))
	var dialErrors []error
	for _, candidate := range candidates {
		candidate.Alternatives = nil
		attempt := domain.ConnectionAttempt{Transport: candidate.Method, Port: candidate.Port, StartedAt: time.Now().UTC()}
		if candidate.JumpHost != nil {
			attempt.JumpHostID = candidate.JumpHost.ID
			attempt.JumpHostName = candidate.JumpHost.Name
			attempt.JumpHostAddress = candidate.JumpHost.Address
			attempt.JumpHostPort = candidate.JumpHost.Port
		}
		session, err := c.Dialer.Dial(ctx, candidate)
		attempt.FinishedAt = time.Now().UTC()
		var transportErr *transport.Error
		if errors.As(err, &transportErr) {
			attempt.Stage = transportErr.Stage
		}
		if err == nil {
			attempt.Status = "success"
			attempt.Stage = "ready"
			attempts = append(attempts, attempt)
			*selected = candidate
			return session, attempts, nil
		}
		attempt.Status = "failed"
		attempt.ErrorCode = transport.ErrorCode(err)
		attempt.ErrorMessage = err.Error()
		attempts = append(attempts, attempt)
		dialErrors = append(dialErrors, err)
	}
	return nil, attempts, errors.Join(dialErrors...)
}

func (c *Collector) Collect(ctx context.Context, device domain.Device, deviceProfile domain.Profile, runID string, target transport.Target) (domain.Run, error) {
	run := domain.Run{ID: runID, DeviceID: device.ID, Status: domain.RunRunning, StartedAt: time.Now().UTC()}
	batches, err := profile.Plan(deviceProfile)
	if err != nil {
		return run, err
	}
	target.CLIPrompts = deviceProfile.Prompts
	target.Enable = deviceProfile.Enable
	for index := range target.Alternatives {
		target.Alternatives[index].CLIPrompts = deviceProfile.Prompts
		target.Alternatives[index].Enable = deviceProfile.Enable
	}
	session, attempts, dialErr := c.dial(ctx, &target)
	run.Attempts = attempts
	if dialErr == nil {
		run.Transport, run.Port = target.Method, target.Port
	}
	for batchIndex, batch := range batches {
		if ctx.Err() != nil {
			run.Status = domain.RunCancelled
			run.FinishedAt = time.Now().UTC()
			return run, ctx.Err()
		}
		if batchIndex > 0 && dialErr == nil {
			session, dialErr = c.Dialer.Dial(ctx, target)
		}
		if dialErr == nil {
			for _, setupCommand := range deviceProfile.SetupCommands {
				if _, setupErr := session.Run(ctx, setupCommand); setupErr != nil {
					dialErr = &transport.Error{Code: "setup_failed", Op: "session setup", Err: setupErr}
					break
				}
			}
		}
		for _, command := range batch {
			result := domain.CommandResult{CommandID: command.ID, Session: batchIndex + 1, StartedAt: time.Now().UTC()}
			if dialErr != nil {
				result.Status, result.ErrorCode, result.ErrorMessage = domain.CommandFailed, transport.ErrorCode(dialErr), dialErr.Error()
				result.FinishedAt = time.Now().UTC()
				run.Results = append(run.Results, result)
				continue
			}
			commandCtx := ctx
			cancel := func() {}
			if command.Timeout > 0 {
				commandCtx, cancel = context.WithTimeout(ctx, command.Timeout)
			}
			result.Data, err = session.Run(commandCtx, command.Command)
			cancel()
			if err != nil {
				result.Status, result.ErrorCode, result.ErrorMessage = domain.CommandFailed, transport.ErrorCode(err), err.Error()
				if errors.Is(err, context.Canceled) {
					run.Status = domain.RunCancelled
				}
			} else {
				result.Status = domain.CommandSuccess
			}
			result.FinishedAt = time.Now().UTC()
			run.Results = append(run.Results, result)
		}
		if session != nil {
			session.Close()
		}
		if dialErr != nil {
			for _, later := range batches[batchIndex+1:] {
				for _, command := range later {
					run.Results = append(run.Results, domain.CommandResult{CommandID: command.ID, Status: domain.CommandSkipped, ErrorCode: "previous_session_failed"})
				}
			}
			break
		}
		if batchIndex < len(batches)-1 && deviceProfile.InterSessionDelay > 0 {
			select {
			case <-time.After(deviceProfile.InterSessionDelay):
			case <-ctx.Done():
				run.Status = domain.RunCancelled
			}
		}
	}
	if run.Status != domain.RunCancelled {
		run.Status = domain.StatusFromResults(run.Results)
	}
	run.FinishedAt = time.Now().UTC()
	return run, nil
}
