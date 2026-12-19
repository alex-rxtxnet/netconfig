package outputparse

import (
	"fmt"
	"regexp"
	"strings"
)

func isBuilder(operationType string) bool {
	return operationType == "regex_rows" || operationType == "delimited_rows" || operationType == "fixed_width_rows"
}

func Validate(cfg Config) error {
	if len(cfg.Operations) == 0 || len(cfg.Operations) > MaxOperations {
		return fmt.Errorf("parser requires 1 to %d operations", MaxOperations)
	}
	last := len(cfg.Operations) - 1
	for index, operation := range cfg.Operations {
		if index == last {
			if !isBuilder(operation.Type) {
				return fmt.Errorf("last operation must create a table")
			}
		} else if operation.Type != "filter_lines" && operation.Type != "skip_lines" {
			return fmt.Errorf("operation %d is not valid before the table builder", index+1)
		}
		switch operation.Type {
		case "filter_lines":
			if operation.Mode != "keep" && operation.Mode != "drop" {
				return fmt.Errorf("filter mode must be keep or drop")
			}
			if _, err := regexp.Compile(operation.Pattern); err != nil {
				return fmt.Errorf("invalid filter regex: %w", err)
			}
		case "skip_lines":
			if operation.Count < 0 {
				return fmt.Errorf("skip count must not be negative")
			}
		case "regex_rows":
			re, err := regexp.Compile(operation.Pattern)
			if err != nil {
				return fmt.Errorf("invalid row regex: %w", err)
			}
			if err := validateColumns(operation.Columns); err != nil {
				return err
			}
			names := re.SubexpNames()
			available := map[string]bool{}
			for _, name := range names {
				if name != "" {
					available[name] = true
				}
			}
			for _, column := range operation.Columns {
				if !available[column.Name] {
					return fmt.Errorf("regex has no named group %q", column.Name)
				}
			}
		case "delimited_rows":
			if (operation.Delimiter == "") == (operation.DelimiterRegex == "") {
				return fmt.Errorf("exactly one delimiter is required")
			}
			if operation.DelimiterRegex != "" {
				if _, err := regexp.Compile(operation.DelimiterRegex); err != nil {
					return fmt.Errorf("invalid delimiter regex: %w", err)
				}
			}
			if err := validateColumns(operation.Columns); err != nil {
				return err
			}
		case "fixed_width_rows":
			if err := validateColumns(operation.Columns); err != nil {
				return err
			}
			for _, column := range operation.Columns {
				if column.Start < 0 || column.Length <= 0 {
					return fmt.Errorf("fixed-width positions must be non-negative and lengths positive")
				}
			}
		default:
			return fmt.Errorf("unknown parser operation %q", operation.Type)
		}
	}
	return nil
}

func validateColumns(columns []Column) error {
	if len(columns) == 0 || len(columns) > MaxColumns {
		return fmt.Errorf("parser requires 1 to %d columns", MaxColumns)
	}
	seen := map[string]bool{}
	for _, column := range columns {
		name := strings.TrimSpace(column.Name)
		if name == "" || seen[name] {
			return fmt.Errorf("column names must be non-empty and unique")
		}
		seen[name] = true
	}
	return nil
}
