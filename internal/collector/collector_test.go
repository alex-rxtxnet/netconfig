package collector

import (
	"context"
	"netconfig/internal/domain"
	"netconfig/internal/transport"
	"testing"
	"time"
)

type fakeSession struct{}

func (fakeSession) Run(ctx context.Context, command string) ([]byte, error) {
	return []byte(command), nil
}
func (fakeSession) Close() error { return nil }

type fakeDialer struct{ calls int }

func (d *fakeDialer) Dial(context.Context, transport.Target) (transport.Session, error) {
	d.calls++
	return fakeSession{}, nil
}

type fallbackDialer struct{ targets []transport.Target }

func (d *fallbackDialer) Dial(_ context.Context, target transport.Target) (transport.Session, error) {
	d.targets = append(d.targets, target)
	if target.Method == "ssh" {
		return nil, &transport.Error{Code: "connection_failed", Op: "ssh dial"}
	}
	return fakeSession{}, nil
}

func TestCollectorFallsBackAfterConnectionFailure(t *testing.T) {
	dialer := &fallbackDialer{}
	collector := Collector{Dialer: dialer}
	profile := domain.Profile{MaxBatches: 1, Commands: []domain.CommandSpec{{ID: "config", Command: "show run", Output: "config.txt"}}}
	run, err := collector.Collect(t.Context(), domain.Device{ID: "dev"}, profile, "run", transport.Target{Method: "ssh", Port: 6522, Alternatives: []transport.Target{{Method: "telnet", Port: 23}}})
	if err != nil || len(dialer.targets) != 2 || dialer.targets[1].Method != "telnet" || run.Results[0].Status != domain.CommandSuccess {
		t.Fatalf("fallback failed: targets=%#v run=%#v err=%v", dialer.targets, run, err)
	}
	if run.Transport != "telnet" || run.Port != 23 || len(run.Attempts) != 2 || run.Attempts[0].Status != "failed" || run.Attempts[1].Status != "success" {
		t.Fatalf("attempts not recorded: %#v", run)
	}
}

func TestCollectorUsesProfilePromptForEveryConnection(t *testing.T) {
	dialer := &fallbackDialer{}
	collector := Collector{Dialer: dialer}
	profile := domain.Profile{Prompts: domain.CLIPrompts{Prompt: `[>#]\s*$`, LoginPrompt: `(?i)login:`}, Enable: domain.EnableConfig{Enabled: true, Command: "enable"}, CommandsPerSession: 1, MaxBatches: 2, Commands: []domain.CommandSpec{{ID: "a", Command: "a", Output: "a.txt"}, {ID: "b", Command: "b", Output: "b.txt"}}}
	_, err := collector.Collect(t.Context(), domain.Device{ID: "dev"}, profile, "run", transport.Target{Method: "ssh", Alternatives: []transport.Target{{Method: "telnet", Port: 23}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(dialer.targets) != 3 {
		t.Fatalf("unexpected targets: %#v", dialer.targets)
	}
	for _, target := range dialer.targets {
		if target.CLIPrompts != profile.Prompts || target.Enable != profile.Enable {
			t.Fatalf("CLI settings not propagated: %#v", target)
		}
	}
}

func TestCollectorReconnectsPerBatch(t *testing.T) {
	dialer := &fakeDialer{}
	collector := Collector{Dialer: dialer}
	profile := domain.Profile{MaxBatches: 3, CommandsPerSession: 1, Commands: []domain.CommandSpec{{ID: "a", Command: "a", Output: "a.txt", Timeout: time.Second}, {ID: "b", Command: "b", Output: "b.txt", Timeout: time.Second}, {ID: "c", Command: "c", Output: "c.txt", Timeout: time.Second}}}
	run, err := collector.Collect(t.Context(), domain.Device{ID: "dev"}, profile, "run", transport.Target{})
	if err != nil {
		t.Fatal(err)
	}
	if dialer.calls != 3 || len(run.Results) != 3 {
		t.Fatalf("calls=%d results=%d", dialer.calls, len(run.Results))
	}
}

type recordingSession struct{ commands *[]string }

func (s recordingSession) Run(_ context.Context, command string) ([]byte, error) {
	*s.commands = append(*s.commands, command)
	return []byte(command), nil
}
func (recordingSession) Close() error { return nil }

type recordingDialer struct{ commands []string }

func (d *recordingDialer) Dial(context.Context, transport.Target) (transport.Session, error) {
	return recordingSession{commands: &d.commands}, nil
}

func TestCollectorRunsSetupCommandsBeforeEveryBatch(t *testing.T) {
	dialer := &recordingDialer{}
	collector := Collector{Dialer: dialer}
	profile := domain.Profile{SetupCommands: []string{"terminal length 0"}, CommandsPerSession: 1, MaxBatches: 2, Commands: []domain.CommandSpec{{ID: "a", Command: "show version", Output: "a.txt"}, {ID: "b", Command: "show run", Output: "b.txt"}}}
	run, err := collector.Collect(t.Context(), domain.Device{ID: "dev"}, profile, "run", transport.Target{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"terminal length 0", "show version", "terminal length 0", "show run"}
	if len(run.Results) != 2 || len(dialer.commands) != len(want) {
		t.Fatalf("results=%#v commands=%#v", run.Results, dialer.commands)
	}
	for index := range want {
		if dialer.commands[index] != want[index] {
			t.Fatalf("commands=%#v, want %#v", dialer.commands, want)
		}
	}
}

type jumpFailureDialer struct{}

func (jumpFailureDialer) Dial(context.Context, transport.Target) (transport.Session, error) {
	return nil, &transport.Error{Code: "jump_authentication", Op: "jump ssh authentication", Stage: "jump_auth"}
}

func TestCollectorRecordsJumpHostAttemptMetadata(t *testing.T) {
	collector := Collector{Dialer: jumpFailureDialer{}}
	profile := domain.Profile{MaxBatches: 1, Commands: []domain.CommandSpec{{ID: "config", Command: "show run", Output: "config.txt"}}}
	target := transport.Target{Method: "ssh-jump", Port: 22, JumpHost: &transport.JumpHostTarget{ID: "lab-jump", Name: "Lab", Address: "192.0.2.20", Port: 2222}}
	run, err := collector.Collect(t.Context(), domain.Device{ID: "dev"}, profile, "run", target)
	if err != nil {
		t.Fatal(err)
	}
	if len(run.Attempts) != 1 {
		t.Fatalf("attempts=%#v", run.Attempts)
	}
	attempt := run.Attempts[0]
	if attempt.Stage != "jump_auth" || attempt.JumpHostID != "lab-jump" || attempt.JumpHostName != "Lab" || attempt.JumpHostAddress != "192.0.2.20" || attempt.JumpHostPort != 2222 {
		t.Fatalf("attempt=%#v", attempt)
	}
}
