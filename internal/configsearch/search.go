package configsearch

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"time"
)

type Scope string

const (
	Current Scope = "current"
	History Scope = "history"
)

type Request struct {
	Query   string
	Scope   Scope
	Device  string
	Command string
	From    *time.Time
	To      *time.Time
	Cursor  string
	Limit   int
}

type Match struct {
	Line   int      `json:"line"`
	Before string   `json:"before"`
	Text   string   `json:"text"`
	After  string   `json:"after"`
	Ranges [][2]int `json:"ranges"`
}

type Result struct {
	DeviceID  string    `json:"device_id"`
	CommandID string    `json:"command_id"`
	Version   string    `json:"version"`
	Date      time.Time `json:"date"`
	Matches   []Match   `json:"matches"`
}

type SearchMatch struct {
	DeviceID  string    `json:"device_id"`
	CommandID string    `json:"command_id"`
	Version   string    `json:"version"`
	Date      time.Time `json:"date"`
	Match     Match     `json:"match"`
}

type Response struct {
	Matches    []SearchMatch `json:"matches"`
	NextCursor string        `json:"next_cursor,omitempty"`
	Partial    bool          `json:"partial"`
}

type cursor struct {
	Query   string     `json:"q"`
	Scope   Scope      `json:"scope"`
	Device  string     `json:"device"`
	Command string     `json:"command"`
	From    *time.Time `json:"from,omitempty"`
	To      *time.Time `json:"to,omitempty"`
	Offset  int        `json:"offset"`
}

func EncodeCursor(request Request, offset int) (string, error) {
	if offset < 0 {
		return "", errors.New("negative cursor offset")
	}
	payload, err := json.Marshal(cursor{Query: request.Query, Scope: request.Scope, Device: request.Device, Command: request.Command, From: request.From, To: request.To, Offset: offset})
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(payload), nil
}

func DecodeCursor(request Request, value string) (int, error) {
	payload, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return 0, fmt.Errorf("invalid cursor")
	}
	var c cursor
	if err := json.Unmarshal(payload, &c); err != nil || c.Offset < 0 {
		return 0, fmt.Errorf("invalid cursor")
	}
	expected := cursor{Query: request.Query, Scope: request.Scope, Device: request.Device, Command: request.Command, From: request.From, To: request.To}
	actual := c
	actual.Offset = 0
	if !reflect.DeepEqual(actual, expected) {
		return 0, fmt.Errorf("cursor does not match search")
	}
	return c.Offset, nil
}
