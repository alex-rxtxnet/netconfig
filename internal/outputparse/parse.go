package outputparse

import (
	"regexp"
	"strings"
)

func Parse(input string, cfg Config) Result {
	if !cfg.Enabled {
		return Result{Status: "disabled"}
	}
	if err := Validate(cfg); err != nil {
		return parseError("invalid_config", "invalid parser configuration", 0, 0)
	}
	if len(input) > MaxInputBytes {
		return parseError("input_too_large", "input exceeds parser limit", 0, 0)
	}
	lines := splitLines(input)
	for index, operation := range cfg.Operations {
		switch operation.Type {
		case "filter_lines":
			re := regexp.MustCompile(operation.Pattern)
			filtered := make([]string, 0, len(lines))
			for _, line := range lines {
				matches := re.MatchString(line)
				if (operation.Mode == "keep" && matches) || (operation.Mode == "drop" && !matches) {
					filtered = append(filtered, line)
				}
			}
			lines = filtered
		case "skip_lines":
			lines = lines[min(operation.Count, len(lines)):]
		default:
			return buildRows(lines, operation, index)
		}
	}
	return parseError("invalid_config", "parser has no table builder", len(cfg.Operations)-1, 0)
}

func splitLines(input string) []string {
	input = strings.ReplaceAll(input, "\r\n", "\n")
	input = strings.ReplaceAll(input, "\r", "\n")
	if input == "" {
		return nil
	}
	lines := strings.Split(input, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func buildRows(lines []string, operation Operation, operationIndex int) Result {
	columns := make([]string, len(operation.Columns))
	for index, column := range operation.Columns {
		columns[index] = strings.TrimSpace(column.Name)
	}
	rows := make([]map[string]string, 0)
	var rowRE, delimiterRE *regexp.Regexp
	if operation.Type == "regex_rows" {
		rowRE = regexp.MustCompile(operation.Pattern)
	}
	if operation.Type == "delimited_rows" && operation.DelimiterRegex != "" {
		delimiterRE = regexp.MustCompile(operation.DelimiterRegex)
	}
	for lineIndex, line := range lines {
		values, matched, shapeErr := extractValues(line, operation, rowRE, delimiterRE)
		if shapeErr {
			return parseError("row_shape", "row does not match the configured columns", operationIndex, lineIndex+1)
		}
		if !matched {
			continue
		}
		if len(rows) >= MaxRows {
			return parseError("too_many_rows", "parser row limit exceeded", operationIndex, lineIndex+1)
		}
		row := make(map[string]string, len(columns))
		for index, value := range values {
			if len(value) > MaxValueBytes {
				return parseError("value_too_large", "parsed value exceeds size limit", operationIndex, lineIndex+1)
			}
			row[columns[index]] = value
		}
		rows = append(rows, row)
	}
	return Result{Status: "success", Columns: columns, Rows: rows, RowCount: len(rows)}
}

func extractValues(line string, operation Operation, rowRE, delimiterRE *regexp.Regexp) ([]string, bool, bool) {
	switch operation.Type {
	case "regex_rows":
		match := rowRE.FindStringSubmatch(line)
		if match == nil {
			return nil, false, false
		}
		names := rowRE.SubexpNames()
		indexes := map[string]int{}
		for index, name := range names {
			if name != "" {
				indexes[name] = index
			}
		}
		values := make([]string, len(operation.Columns))
		for index, column := range operation.Columns {
			if group := indexes[column.Name]; group > 0 && group < len(match) {
				values[index] = match[group]
			}
		}
		return values, true, false
	case "delimited_rows":
		var fields []string
		if delimiterRE != nil {
			fields = delimiterRE.Split(line, -1)
		} else {
			fields = strings.Split(line, operation.Delimiter)
		}
		if operation.Strict && len(fields) != len(operation.Columns) {
			return nil, true, true
		}
		values := make([]string, len(operation.Columns))
		copy(values, fields)
		return values, true, false
	case "fixed_width_rows":
		values := make([]string, len(operation.Columns))
		for index, column := range operation.Columns {
			end := column.Start + column.Length
			if operation.Strict && (column.Start > len(line) || end > len(line)) {
				return nil, true, true
			}
			if column.Start >= len(line) {
				continue
			}
			values[index] = strings.TrimSpace(line[column.Start:min(end, len(line))])
		}
		return values, true, false
	default:
		return nil, false, true
	}
}

func parseError(code, message string, operation, line int) Result {
	return Result{Status: "error", Error: &Error{Code: code, Message: message, Operation: operation, Line: line}}
}
