package inventory

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"

	"netconfig/internal/domain"
)

type SourceConfig = domain.SourceConfig
type FieldMapping = domain.FieldMapping
type SourceRecord = domain.SourceRecord

type Reader interface {
	Read(context.Context, SourceConfig, string) ([]SourceRecord, error)
}

func StableDeviceID(sourceID, externalID string) string {
	sum := sha256.Sum256([]byte(sourceID + "\x00" + externalID))
	return "src-" + hex.EncodeToString(sum[:12])
}

func settingString(config SourceConfig, key string) string {
	switch value := config.Settings[key].(type) {
	case string:
		return strings.TrimSpace(value)
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	case int:
		return strconv.Itoa(value)
	default:
		return ""
	}
}

func normalizeRecord(config SourceConfig, values map[string]string) (SourceRecord, error) {
	mapping := config.Mapping
	record := SourceRecord{
		SourceID: config.ID, ExternalID: strings.TrimSpace(values[mapping.ExternalID]),
		Hostname: strings.TrimSpace(values[mapping.Hostname]), Address: strings.TrimSpace(values[mapping.Address]),
		Vendor: strings.TrimSpace(values[mapping.Vendor]), Model: strings.TrimSpace(values[mapping.Model]),
	}
	if record.ExternalID == "" {
		record.ExternalID = record.Hostname
	}
	if record.Hostname == "" || record.Address == "" {
		return SourceRecord{}, errors.New("hostname and address are required")
	}
	return record, nil
}
