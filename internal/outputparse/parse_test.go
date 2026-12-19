package outputparse_test

import (
	"netconfig/internal/outputparse"
	"os"
	"strings"
	"testing"
)

func TestFilterAndSkip(t *testing.T) {
	cfg := outputparse.Config{Enabled: true, Operations: []outputparse.Operation{
		{Type: "skip_lines", Count: 1},
		{Type: "filter_lines", Pattern: `(?i)down`, Mode: "drop"},
		{Type: "delimited_rows", Delimiter: ",", Columns: []outputparse.Column{{Name: "port"}, {Name: "status"}}, Strict: true},
	}}
	got := outputparse.Parse("Port,Status\neth1,up\neth2,down\neth3,up\n", cfg)
	if got.Status != "success" || got.RowCount != 2 || got.Rows[1]["port"] != "eth3" {
		t.Fatalf("%#v", got)
	}
}

func TestParseFailureDoesNotReturnPartialRows(t *testing.T) {
	cfg := outputparse.Config{Enabled: true, Operations: []outputparse.Operation{{Type: "delimited_rows", Delimiter: ",", Strict: true, Columns: []outputparse.Column{{Name: "a"}, {Name: "b"}}}}}
	got := outputparse.Parse("1,2\n3\n", cfg)
	if got.Status != "error" || got.Error.Code != "row_shape" || got.Error.Operation != 0 || got.Error.Line != 2 || got.Rows != nil {
		t.Fatalf("%#v", got)
	}
}

func TestRegexRows(t *testing.T) {
	cfg := outputparse.Config{Enabled: true, Operations: []outputparse.Operation{{Type: "regex_rows", Pattern: `^(?P<port>\S+)\s+(?P<status>up|down)$`, Columns: []outputparse.Column{{Name: "port"}, {Name: "status"}}}}}
	got := outputparse.Parse("eth1 up\neth2 down\nignored\n", cfg)
	if got.RowCount != 2 || got.Rows[0]["port"] != "eth1" || got.Rows[1]["status"] != "down" {
		t.Fatalf("%#v", got)
	}
}

func TestRegexRowsUnicodeAndUnmatchedGroup(t *testing.T) {
	cfg := outputparse.Config{Enabled: true, Operations: []outputparse.Operation{{Type: "regex_rows", Pattern: `^(?P<name>[а-я]+)(?:-(?P<suffix>\d+))?$`, Columns: []outputparse.Column{{Name: "name"}, {Name: "suffix"}}}}}
	got := outputparse.Parse("порт-12\nмост\n", cfg)
	if got.Status != "success" || got.Rows[0]["name"] != "порт" || got.Rows[0]["suffix"] != "12" || got.Rows[1]["suffix"] != "" {
		t.Fatalf("%#v", got)
	}
}

func TestDelimitedNonStrictPadsAndTruncates(t *testing.T) {
	cfg := outputparse.Config{Enabled: true, Operations: []outputparse.Operation{{Type: "delimited_rows", Delimiter: ",", Columns: []outputparse.Column{{Name: "a"}, {Name: "b"}}}}}
	got := outputparse.Parse("1\n1,2,3\n", cfg)
	if got.Rows[0]["b"] != "" || got.Rows[1]["b"] != "2" {
		t.Fatalf("%#v", got)
	}
}

func TestDelimitedRegex(t *testing.T) {
	cfg := outputparse.Config{Enabled: true, Operations: []outputparse.Operation{{Type: "delimited_rows", DelimiterRegex: `\s+`, Columns: []outputparse.Column{{Name: "port"}, {Name: "status"}}, Strict: true}}}
	got := outputparse.Parse("eth1   up\n", cfg)
	if got.Status != "success" || got.Rows[0]["status"] != "up" {
		t.Fatalf("%#v", got)
	}
}

func TestFixedWidth(t *testing.T) {
	cfg := outputparse.Config{Enabled: true, Operations: []outputparse.Operation{{Type: "fixed_width_rows", Columns: []outputparse.Column{{Name: "port", Start: 0, Length: 4}, {Name: "status", Start: 5, Length: 4}}}}}
	got := outputparse.Parse("eth1 up\n", cfg)
	if got.Status != "success" || got.Rows[0]["port"] != "eth1" || got.Rows[0]["status"] != "up" {
		t.Fatalf("%#v", got)
	}
}

func TestEmptyAndDisabledResults(t *testing.T) {
	disabled := outputparse.Parse("secret", outputparse.Config{})
	if disabled.Status != "disabled" {
		t.Fatalf("%#v", disabled)
	}
	cfg := outputparse.Config{Enabled: true, Operations: []outputparse.Operation{{Type: "regex_rows", Pattern: `^(?P<port>eth\d+)$`, Columns: []outputparse.Column{{Name: "port"}}}}}
	got := outputparse.Parse("nothing\n", cfg)
	if got.Status != "success" || got.RowCount != 0 || len(got.Rows) != 0 {
		t.Fatalf("%#v", got)
	}
}

func TestInputLimit(t *testing.T) {
	cfg := outputparse.Config{Enabled: true, Operations: []outputparse.Operation{{Type: "delimited_rows", Delimiter: ",", Columns: []outputparse.Column{{Name: "a"}}}}}
	got := outputparse.Parse(strings.Repeat("x", outputparse.MaxInputBytes+1), cfg)
	if got.Status != "error" || got.Error.Code != "input_too_large" {
		t.Fatalf("%#v", got)
	}
}

func TestCiscoFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/cisco-interfaces.txt")
	if err != nil {
		t.Fatal(err)
	}
	cfg := outputparse.Config{Enabled: true, Operations: []outputparse.Operation{
		{Type: "skip_lines", Count: 1},
		{Type: "regex_rows", Pattern: `^(?P<port>\S+)\s+(?P<address>\S+)\s+\S+\s+\S+\s+(?P<status>up|down)\s+(?P<protocol>up|down)`, Columns: []outputparse.Column{{Name: "port"}, {Name: "address"}, {Name: "status"}, {Name: "protocol"}}},
	}}
	got := outputparse.Parse(string(data), cfg)
	if got.Status != "success" || got.RowCount != 2 || got.Rows[0]["port"] != "GigabitEthernet0/0" || got.Rows[1]["status"] != "down" {
		t.Fatalf("%#v", got)
	}
}

func TestMikrotikFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/mikrotik-interfaces.txt")
	if err != nil {
		t.Fatal(err)
	}
	cfg := outputparse.Config{Enabled: true, Operations: []outputparse.Operation{{Type: "regex_rows", Pattern: `^(?P<index>\d+)\s+(?P<name>\S+)\s+(?P<type>\S+)\s+(?P<mtu>\d+)$`, Columns: []outputparse.Column{{Name: "index"}, {Name: "name"}, {Name: "type"}, {Name: "mtu"}}}}}
	got := outputparse.Parse(string(data), cfg)
	if got.Status != "success" || got.RowCount != 2 || got.Rows[1]["name"] != "ether2" {
		t.Fatalf("%#v", got)
	}
}
