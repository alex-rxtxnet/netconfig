package inventory

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
)

type CSVReader struct{}

func (CSVReader) Read(ctx context.Context, config SourceConfig, _ string) ([]SourceRecord, error) {
	path := settingString(config, "path")
	if path == "" {
		return nil, errors.New("CSV path is required")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, errors.New("cannot open CSV source")
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || info.Size() > 16<<20 {
		return nil, errors.New("CSV source exceeds the 16 MiB limit")
	}
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	delimiter := settingString(config, "delimiter")
	if delimiter != "" {
		runes := []rune(delimiter)
		if len(runes) != 1 {
			return nil, errors.New("CSV delimiter must be one character")
		}
		reader.Comma = runes[0]
	}
	headers, err := reader.Read()
	if err != nil {
		return nil, errors.New("CSV header is missing or invalid")
	}
	columns := make(map[string]int, len(headers))
	for index, header := range headers {
		columns[header] = index
	}
	for _, name := range []string{config.Mapping.Hostname, config.Mapping.Address, config.Mapping.Vendor, config.Mapping.Model} {
		if _, ok := columns[name]; !ok {
			return nil, fmt.Errorf("CSV column %q is missing", name)
		}
	}
	seen := map[string]bool{}
	var records []SourceRecord
	for line := 2; ; line++ {
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		row, readErr := reader.Read()
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return nil, fmt.Errorf("cannot read CSV line %d", line)
		}
		values := map[string]string{}
		for name, index := range columns {
			if index < len(row) {
				values[name] = row[index]
			}
		}
		record, normalizeErr := normalizeRecord(config, values)
		if normalizeErr != nil {
			return nil, fmt.Errorf("invalid CSV line %d: %w", line, normalizeErr)
		}
		if seen[record.ExternalID] {
			return nil, errors.New("duplicate external ID in CSV source")
		}
		seen[record.ExternalID] = true
		records = append(records, record)
		if config.MaxRecords > 0 && len(records) > config.MaxRecords {
			return nil, errors.New("CSV source exceeds the record limit")
		}
	}
	return records, nil
}
