package outputparse_test

import (
	"netconfig/internal/outputparse"
	"testing"
)

func TestValidateRejectsInvalidChains(t *testing.T) {
	cases := []outputparse.Config{
		{Enabled: true},
		{Enabled: true, Operations: []outputparse.Operation{{Type: "skip_lines", Count: 1}}},
		{Enabled: true, Operations: []outputparse.Operation{{Type: "regex_rows", Pattern: "(", Columns: []outputparse.Column{{Name: "port"}}}}},
		{Enabled: true, Operations: []outputparse.Operation{{Type: "delimited_rows", Delimiter: " ", Columns: []outputparse.Column{{Name: "port"}, {Name: "port"}}}}},
		{Enabled: true, Operations: []outputparse.Operation{{Type: "unknown"}}},
		{Enabled: true, Operations: []outputparse.Operation{{Type: "filter_lines", Pattern: "up", Mode: "invalid"}, {Type: "delimited_rows", Delimiter: ",", Columns: []outputparse.Column{{Name: "port"}}}}},
		{Enabled: true, Operations: []outputparse.Operation{{Type: "delimited_rows", Delimiter: ",", DelimiterRegex: ",", Columns: []outputparse.Column{{Name: "port"}}}}},
		{Enabled: true, Operations: []outputparse.Operation{{Type: "fixed_width_rows", Columns: []outputparse.Column{{Name: "port", Start: -1, Length: 2}}}}},
	}
	for _, cfg := range cases {
		if err := outputparse.Validate(cfg); err == nil {
			t.Fatalf("accepted %#v", cfg)
		}
	}
}

func TestValidateAcceptsChain(t *testing.T) {
	cfg := outputparse.Config{Enabled: true, Operations: []outputparse.Operation{
		{Type: "skip_lines", Count: 1},
		{Type: "filter_lines", Pattern: "eth", Mode: "keep"},
		{Type: "delimited_rows", Delimiter: ",", Columns: []outputparse.Column{{Name: "port"}, {Name: "status"}}},
	}}
	if err := outputparse.Validate(cfg); err != nil {
		t.Fatal(err)
	}
}
