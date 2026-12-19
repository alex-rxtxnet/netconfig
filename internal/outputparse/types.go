package outputparse

const (
	MaxInputBytes = 4 << 20
	MaxOperations = 16
	MaxRows       = 100000
	MaxColumns    = 64
	MaxValueBytes = 65536
)

type Config struct {
	Enabled    bool        `yaml:"enabled" json:"enabled"`
	Operations []Operation `yaml:"operations" json:"operations"`
}

type Operation struct {
	Type           string   `yaml:"type" json:"type"`
	Pattern        string   `yaml:"pattern,omitempty" json:"pattern,omitempty"`
	Mode           string   `yaml:"mode,omitempty" json:"mode,omitempty"`
	Count          int      `yaml:"count,omitempty" json:"count,omitempty"`
	Delimiter      string   `yaml:"delimiter,omitempty" json:"delimiter,omitempty"`
	DelimiterRegex string   `yaml:"delimiter_regex,omitempty" json:"delimiter_regex,omitempty"`
	Columns        []Column `yaml:"columns,omitempty" json:"columns,omitempty"`
	Strict         bool     `yaml:"strict,omitempty" json:"strict,omitempty"`
}

type Column struct {
	Name   string `yaml:"name" json:"name"`
	Start  int    `yaml:"start,omitempty" json:"start,omitempty"`
	Length int    `yaml:"length,omitempty" json:"length,omitempty"`
}

type Result struct {
	Status   string              `json:"status"`
	Columns  []string            `json:"columns,omitempty"`
	Rows     []map[string]string `json:"rows,omitempty"`
	RowCount int                 `json:"row_count"`
	Error    *Error              `json:"error,omitempty"`
}

type Error struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Operation int    `json:"operation"`
	Line      int    `json:"line,omitempty"`
}
