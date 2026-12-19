package profile

import (
	"netconfig/internal/domain"
	"netconfig/internal/sanitize"
	"testing"
)

func TestPlanReconnectsBetweenCommandBatches(t *testing.T) {
	profile := domain.Profile{Name: "test", CommandsPerSession: 2, MaxBatches: 2, Commands: []domain.CommandSpec{{ID: "a", Command: "a", Output: "a.txt"}, {ID: "b", Command: "b", Output: "b.txt"}, {ID: "c", Command: "c", Output: "c.txt"}}}
	batches, err := Plan(profile)
	if err != nil {
		t.Fatal(err)
	}
	if len(batches) != 2 || len(batches[0]) != 2 || len(batches[1]) != 1 {
		t.Fatalf("unexpected batches: %#v", batches)
	}
}

func TestPlanRejectsExcessBatches(t *testing.T) {
	profile := domain.Profile{CommandsPerSession: 1, MaxBatches: 1, Commands: []domain.CommandSpec{{ID: "a", Command: "a", Output: "a.txt"}, {ID: "b", Command: "b", Output: "b.txt"}}}
	if _, err := Plan(profile); err == nil {
		t.Fatal("expected max batches error")
	}
}

func TestParseReplacements(t *testing.T) {
	parsed, err := Parse([]byte("name: test\ncommands_per_session: 0\nmax_batches: 1\nreplacements:\n  - pattern: '(password=)[^ ]+'\n    replacement: '${1}XXXXX'\ncommands:\n  - id: config\n    command: show run\n    output: config.txt\n"))
	if err != nil || len(parsed.Replacements) != 1 || parsed.Replacements[0].Replacement != "${1}XXXXX" {
		t.Fatalf("replacement not parsed: %#v %v", parsed, err)
	}
}

func TestParseRejectsInvalidReplacement(t *testing.T) {
	_, err := Parse([]byte("name: test\nmax_batches: 1\nreplacements:\n  - pattern: '['\n    replacement: ''\ncommands:\n  - id: config\n    command: show run\n    output: config.txt\n"))
	if err == nil {
		t.Fatal("expected invalid regular expression error")
	}
}

func TestParseInteractiveCLI(t *testing.T) {
	parsed, err := Parse([]byte("name: test\nprompt: '[>#]\\s*$'\nlogin_prompt: '(?i)login:\\s*$'\npassword_prompt: '(?i)password:\\s*$'\ncontinue_prompt: '(?i)press.*enter.*continue'\nenable:\n  enabled: true\n  command: enable\n  password_prompt: '(?i)password:\\s*$'\nmax_batches: 1\ncommands:\n  - id: config\n    command: show run\n    output: config.txt\n"))
	if err != nil || parsed.Prompts.Prompt != `[>#]\s*$` || parsed.Prompts.LoginPrompt == "" || !parsed.Enable.Enabled || parsed.Enable.Command != "enable" {
		t.Fatalf("interactive CLI not parsed: %#v %v", parsed, err)
	}
}

func TestParseEnableCredentialGroup(t *testing.T) {
	parsed, err := Parse([]byte("name: test\nenable:\n  enabled: true\n  command: enable\n  credential_id: cisco-enable\nmax_batches: 1\ncommands:\n  - id: config\n    command: show run\n    output: config.txt\n"))
	if err != nil || parsed.Enable.CredentialID != "cisco-enable" {
		t.Fatalf("enable credential group not parsed: %#v %v", parsed.Enable, err)
	}
}

func TestParseRejectsInvalidLoginPrompt(t *testing.T) {
	_, err := Parse([]byte("name: test\nlogin_prompt: '['\nmax_batches: 1\ncommands:\n  - id: config\n    command: show run\n    output: config.txt\n"))
	if err == nil {
		t.Fatal("expected invalid login prompt error")
	}
}

func TestParseRejectsInvalidPrompt(t *testing.T) {
	_, err := Parse([]byte("name: test\nprompt: '['\nmax_batches: 1\ncommands:\n  - id: config\n    command: show run\n    output: config.txt\n"))
	if err == nil {
		t.Fatal("expected invalid prompt error")
	}
}

func TestProfileParsesCommandParser(t *testing.T) {
	parsed, err := Parse([]byte(`name: test
prompt: '[>#]\s*$'
max_batches: 1
commands:
  - id: ports
    command: show interfaces
    output: ports.txt
    timeout: 30s
    parser:
      enabled: true
      operations:
        - type: skip_lines
          count: 1
        - type: delimited_rows
          delimiter: ","
          columns: [{name: port}, {name: status}]
`))
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Commands[0].Parser == nil || len(parsed.Commands[0].Parser.Operations) != 2 {
		t.Fatalf("%#v", parsed.Commands[0].Parser)
	}
}

func TestProfileRejectsInvalidCommandParser(t *testing.T) {
	_, err := Parse([]byte("name: test\nmax_batches: 1\ncommands:\n  - id: ports\n    command: show interfaces\n    output: ports.txt\n    parser:\n      enabled: true\n      operations: []\n"))
	if err == nil {
		t.Fatal("expected invalid parser error")
	}
}

func TestLoadMikrotikProfileDurations(t *testing.T) {
	profile, err := LoadFile("testdata/mikrotik.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(profile.Commands) != 4 || profile.Commands[0].Timeout.String() != "20s" {
		t.Fatalf("unexpected profile: %#v", profile)
	}
}

func TestMikrotikProfileNormalizesVolatileResourceFields(t *testing.T) {
	profile, err := LoadFile("testdata/mikrotik.yaml")
	if err != nil {
		t.Fatal(err)
	}
	input := "uptime: 2h33m49s\nversion: 6.49.19\nfree-memory: 474.8MiB\ncpu-load: 16%\nwrite-sect-since-reboot: 1352\nwrite-sect-total: 1352\n"
	got, err := sanitize.Mask(input, profile.Replacements)
	if err != nil {
		t.Fatal(err)
	}
	want := "uptime: <volatile>\nversion: 6.49.19\nfree-memory: <volatile>\ncpu-load: <volatile>\nwrite-sect-since-reboot: <volatile>\nwrite-sect-total: <volatile>\n"
	if got != want {
		t.Fatalf("unexpected normalized resource output:\n%s", got)
	}
}
