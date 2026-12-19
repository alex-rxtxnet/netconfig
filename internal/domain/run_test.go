package domain

import "testing"

func TestStatusFromResults(t *testing.T) {
	tests := []struct {
		name    string
		results []CommandResult
		want    RunStatus
	}{
		{"changed", []CommandResult{{Status: CommandChanged}}, RunSuccess},
		{"unchanged", []CommandResult{{Status: CommandUnchanged}}, RunUnchanged},
		{"partial", []CommandResult{{Status: CommandSuccess}, {Status: CommandFailed}}, RunPartial},
		{"all failed", []CommandResult{{Status: CommandFailed}, {Status: CommandSkipped}}, RunFailed},
		{"empty", nil, RunFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StatusFromResults(tt.results); got != tt.want {
				t.Fatalf("got %q want %q", got, tt.want)
			}
		})
	}
}

func TestBatches(t *testing.T) {
	commands := []CommandSpec{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	if got := Batches(commands, 1); len(got) != 3 {
		t.Fatalf("got %d batches", len(got))
	}
	if got := Batches(commands, 2); len(got) != 2 || len(got[0]) != 2 {
		t.Fatalf("unexpected batches: %#v", got)
	}
	if got := Batches(commands, 0); len(got) != 1 {
		t.Fatalf("got %d batches", len(got))
	}
}
