package configsearch

import (
	"bufio"
	"strings"
)

func FindMatches(content, query string) []Match {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil
	}
	queryRunes := []rune(query)
	var matches []Match
	scanner := bufio.NewScanner(strings.NewReader(content))
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	var previous string
	lineNumber := 0
	var pending *Match
	flushPending := func(after string) {
		if pending != nil {
			pending.After = after
			matches = append(matches, *pending)
			pending = nil
		}
	}
	for scanner.Scan() {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		lineNumber++
		flushPending(line)
		if ranges := matchRanges(line, queryRunes); len(ranges) > 0 {
			match := Match{Line: lineNumber, Before: previous, Text: line, Ranges: ranges}
			pending = &match
		}
		previous = line
	}
	flushPending("")
	return matches
}

func matchRanges(line string, query []rune) [][2]int {
	lineRunes := []rune(line)
	if len(query) > len(lineRunes) {
		return nil
	}
	var ranges [][2]int
	for start := 0; start+len(query) <= len(lineRunes); {
		if strings.EqualFold(string(lineRunes[start:start+len(query)]), string(query)) {
			ranges = append(ranges, [2]int{len(string(lineRunes[:start])), len(string(lineRunes[:start+len(query)]))})
			start += len(query)
		} else {
			start++
		}
	}
	return ranges
}
