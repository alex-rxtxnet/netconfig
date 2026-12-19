package sanitize

import (
	"strings"
	"testing"
)

func TestRouterOSExportTimestampIsNormalized(t *testing.T) {
	input := "# nov/02/2026 06:21:26 by RouterOS 6.49.19\n/interface bridge\n"
	got, err := Mask(input, []Rule{{Pattern: `(?m)^# .* by RouterOS`, Replacement: `# export timestamp removed by RouterOS`}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "06:21:26") {
		t.Fatalf("timestamp was not normalized: %q", got)
	}
}

func TestMikrotikSecretsAreMasked(t *testing.T) {
	input := "password=very-secret ipsec-secret=another-secret\r\n\x1b[9999B"
	clean := string(Clean([]byte(input)))
	got, err := Mask(clean, []Rule{{Pattern: `(password=)[^ \r\n]+`, Replacement: `${1}XXXXX`}, {Pattern: `(ipsec-secret=)[^ \r\n]+`, Replacement: `${1}XXXXX`}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "very-secret") || strings.Contains(got, "another-secret") {
		t.Fatalf("secret leaked: %q", got)
	}
	want := "password=XXXXX ipsec-secret=XXXXX\n"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
