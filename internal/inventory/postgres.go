package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/mattn/go-sqlite3"
)

func ValidateReadOnlyQuery(query string) error {
	var clean strings.Builder
	state := byte(0)
	for index := 0; index < len(query); index++ {
		char := query[index]
		next := byte(0)
		if index+1 < len(query) {
			next = query[index+1]
		}
		switch state {
		case '\'':
			if char == '\'' && next == '\'' {
				index++
				continue
			}
			if char == '\'' {
				state = 0
			}
			clean.WriteByte(' ')
		case '"':
			if char == '"' {
				state = 0
			}
			clean.WriteByte(' ')
		case '-':
			if char == '\n' {
				state = 0
				clean.WriteByte('\n')
			} else {
				clean.WriteByte(' ')
			}
		case '*':
			if char == '*' && next == '/' {
				state = 0
				index++
			}
			clean.WriteByte(' ')
		default:
			if char == '-' && next == '-' {
				state = '-'
				index++
				clean.WriteByte(' ')
			} else if char == '/' && next == '*' {
				state = '*'
				index++
				clean.WriteByte(' ')
			} else if char == '\'' || char == '"' {
				state = char
				clean.WriteByte(' ')
			} else {
				clean.WriteByte(char)
			}
		}
	}
	text := strings.TrimSpace(clean.String())
	text = strings.TrimSpace(strings.TrimSuffix(text, ";"))
	if text == "" || strings.Contains(text, ";") {
		return errors.New("exactly one SQL statement is required")
	}
	words := strings.FieldsFunc(text, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune("(),", r) })
	if len(words) == 0 || (strings.ToUpper(words[0]) != "SELECT" && strings.ToUpper(words[0]) != "WITH") {
		return errors.New("only SELECT or WITH queries are allowed")
	}
	forbidden := map[string]bool{"INSERT": true, "UPDATE": true, "DELETE": true, "DROP": true, "ALTER": true, "TRUNCATE": true, "COPY": true, "CALL": true, "DO": true, "GRANT": true, "REVOKE": true, "CREATE": true, "MERGE": true, "INTO": true}
	for _, word := range words {
		if forbidden[strings.ToUpper(strings.Trim(word, "[]`"))] {
			return errors.New("SQL query contains a write operation")
		}
	}
	return nil
}

type SQLReader struct {
	DB *sql.DB
}

// PostgresReader is kept as an alias for existing integrations.
type PostgresReader = SQLReader

func (r SQLReader) Read(ctx context.Context, config SourceConfig, secret string) ([]SourceRecord, error) {
	query := settingString(config, "query")
	if err := ValidateReadOnlyQuery(query); err != nil {
		return nil, err
	}
	label := strings.ToUpper(config.Type)
	if config.Type == "postgresql" {
		label = "PostgreSQL"
	}
	db := r.DB
	if db == nil {
		opened, err := openSQL(config, secret)
		if err != nil {
			return nil, err
		}
		defer opened.Close()
		db = opened
	}
	if config.TimeoutSeconds > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(config.TimeoutSeconds)*time.Second)
		defer cancel()
	}
	var rows *sql.Rows
	var err error
	if config.Type == "sqlite" {
		rows, err = db.QueryContext(ctx, query)
	} else {
		var tx *sql.Tx
		tx, err = db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err == nil {
			defer tx.Rollback()
			rows, err = tx.QueryContext(ctx, query)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("%s inventory query failed", label)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var records []SourceRecord
	seen := map[string]bool{}
	for rows.Next() {
		raw := make([]sql.RawBytes, len(columns))
		destinations := make([]any, len(columns))
		for index := range raw {
			destinations[index] = &raw[index]
		}
		if err = rows.Scan(destinations...); err != nil {
			return nil, fmt.Errorf("cannot scan %s inventory row", label)
		}
		values := map[string]string{}
		for index, name := range columns {
			values[name] = string(raw[index])
		}
		record, normalizeErr := normalizeRecord(config, values)
		if normalizeErr != nil {
			return nil, fmt.Errorf("invalid %s inventory row: %w", label, normalizeErr)
		}
		if seen[record.ExternalID] {
			return nil, fmt.Errorf("duplicate external ID in %s source", label)
		}
		seen[record.ExternalID] = true
		records = append(records, record)
		if config.MaxRecords > 0 && len(records) > config.MaxRecords {
			return nil, fmt.Errorf("%s source exceeds the record limit", label)
		}
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s inventory read was incomplete", label)
	}
	return records, nil
}

func openSQL(config SourceConfig, secret string) (*sql.DB, error) {
	switch config.Type {
	case "sqlite":
		path := settingString(config, "path")
		if path == "" {
			return nil, errors.New("SQLite path is required")
		}
		dsn := &url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro"}
		return sql.Open("sqlite3", dsn.String())
	case "mysql":
		host := settingString(config, "host")
		if host == "" {
			return nil, errors.New("MySQL host is required")
		}
		port, _ := strconv.Atoi(settingString(config, "port"))
		if port == 0 {
			port = 3306
		}
		tlsMode := settingString(config, "tls")
		if tlsMode == "" || tlsMode == "disable" {
			tlsMode = "false"
		}
		connection := mysql.Config{User: settingString(config, "username"), Passwd: secret, Net: "tcp", Addr: net.JoinHostPort(host, strconv.Itoa(port)), DBName: settingString(config, "database"), TLSConfig: tlsMode, ReadTimeout: time.Duration(config.TimeoutSeconds) * time.Second}
		return sql.Open("mysql", connection.FormatDSN())
	case "postgresql":
		host := settingString(config, "host")
		if host == "" {
			return nil, errors.New("PostgreSQL host is required")
		}
		port, _ := strconv.Atoi(settingString(config, "port"))
		if port == 0 {
			port = 5432
		}
		sslMode := settingString(config, "sslmode")
		if sslMode == "" {
			sslMode = "require"
		}
		dsn := &url.URL{Scheme: "postgresql", User: url.UserPassword(settingString(config, "username"), secret), Host: net.JoinHostPort(host, strconv.Itoa(port)), Path: settingString(config, "database"), RawQuery: url.Values{"sslmode": []string{sslMode}}.Encode()}
		return sql.Open("pgx", dsn.String())
	default:
		return nil, errors.New("unsupported SQL source type")
	}
}
