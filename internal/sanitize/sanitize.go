package sanitize

import (
	"fmt"
	"regexp"
	"strings"
)

var ansi = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)
var backspace = regexp.MustCompile(`.\x08`)

type Rule struct {
	Pattern     string `yaml:"pattern" json:"pattern"`
	Replacement string `yaml:"replacement" json:"replacement"`
}

func Clean(output []byte) []byte {
	text := strings.ReplaceAll(string(output), "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = ansi.ReplaceAllString(text, "")
	for backspace.MatchString(text) {
		text = backspace.ReplaceAllString(text, "")
	}
	return []byte(text)
}

func Mask(input string, rules []Rule) (string, error) {
	result := input
	for _, rule := range rules {
		expression, err := regexp.Compile(rule.Pattern)
		if err != nil {
			return "", fmt.Errorf("invalid sanitizing pattern: %w", err)
		}
		result = expression.ReplaceAllString(result, rule.Replacement)
	}
	return result, nil
}
