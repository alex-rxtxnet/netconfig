package transport

import (
	"reflect"
	"testing"

	"netconfig/internal/domain"
)

func TestCLIEnableWaitsForPromptAfterRepeatedPasswordPrompt(t *testing.T) {
	config, err := compileCLIPrompts(domain.CLIPrompts{Prompt: `[>#]\s*$`}, domain.EnableConfig{Enabled: true, Command: "enable"}, "")
	if err != nil {
		t.Fatal(err)
	}
	chunks := []string{"Password: ", " \r\nPassword:", "R1# "}
	read := func(match func([]byte) bool) ([]byte, error) {
		var output []byte
		for len(chunks) > 0 {
			output = append(output, chunks[0]...)
			chunks = chunks[1:]
			if match(output) {
				return output, nil
			}
		}
		t.Fatal("unexpected read after privileged prompt")
		return nil, nil
	}
	var writes []string
	write := func(value string) error {
		writes = append(writes, value)
		return nil
	}

	if err := cliEnable(read, write, config, ">", []string{"secret"}); err != nil {
		t.Fatalf("enable failed: %v", err)
	}
	if expected := []string{"enable\r\n", "secret\r\n"}; !reflect.DeepEqual(writes, expected) {
		t.Fatalf("writes=%q; want %q", writes, expected)
	}
}
