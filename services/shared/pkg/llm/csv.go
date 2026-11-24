package llm

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// CSV column types accepted by CSVSpec (F-EXE-05).
const (
	CSVString = "string"
	CSVInt    = "int"
	CSVNumber = "number"
	CSVBool   = "bool"
	CSVDate   = "date" // YYYY-MM-DD
)

// CSVColumn is one expected column, in order.
type CSVColumn struct {
	Name     string `json:"name"`
	Type     string `json:"type"`     // one of the CSV* constants; empty = string
	Required bool   `json:"required"` // an empty cell is a violation
}

// CSVSpec describes the CSV an agent must produce: exact header order, the
// type of each column and the delimiter.
type CSVSpec struct {
	Columns   []CSVColumn `json:"columns"`
	Delimiter string      `json:"delimiter"` // one character; empty = ","
	MaxRows   int         `json:"max_rows"`  // 0 = unlimited
}

// maxCSVViolations caps the report so a broken file cannot flood a repair turn.
const maxCSVViolations = 50

// ValidateCSV checks data against spec: the header must list the columns in
// order, every row must have that many fields, and each cell must parse as its
// column type. Violations name the line and column, never the cell value, so
// the result can be logged and sent back to the model without echoing data.
func ValidateCSV(data []byte, spec CSVSpec) ([]string, error) {
	if len(spec.Columns) == 0 {
		return nil, errors.New("csv spec has no columns")
	}
	delim := ','
	if spec.Delimiter != "" {
		r, size := utf8.DecodeRuneInString(spec.Delimiter)
		if size != len(spec.Delimiter) || r == '"' || r == '\r' || r == '\n' {
			return nil, fmt.Errorf("csv delimiter must be a single character other than quote or newline, got %q", spec.Delimiter)
		}
		delim = r
	}
	for _, c := range spec.Columns {
		switch c.Type {
		case "", CSVString, CSVInt, CSVNumber, CSVBool, CSVDate:
		default:
			return nil, fmt.Errorf("csv spec column %q has unknown type %q", c.Name, c.Type)
		}
	}

	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return []string{"csv is empty"}, errors.New("empty CSV output")
	}
	r := csv.NewReader(bytes.NewReader(trimmed))
	r.Comma = delim
	r.FieldsPerRecord = -1 // checked below with a clearer message

	var violations []string
	add := func(format string, args ...any) bool {
		violations = append(violations, fmt.Sprintf(format, args...))
		return len(violations) < maxCSVViolations
	}

	header, err := r.Read()
	if err != nil {
		return []string{fmt.Sprintf("line 1: cannot read header: %v", err)}, err
	}
	if len(header) != len(spec.Columns) {
		add("line 1: header has %d columns, want %d (%s)", len(header), len(spec.Columns), columnNames(spec.Columns))
	}
	for i, c := range spec.Columns {
		if i >= len(header) {
			break
		}
		if strings.TrimSpace(header[i]) != c.Name {
			add("line 1: column %d is %q, want %q", i+1, strings.TrimSpace(header[i]), c.Name)
		}
	}

	rows := 0
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		line, _ := r.FieldPos(0)
		if err != nil {
			add("line %d: %v", line, err)
			break
		}
		rows++
		if spec.MaxRows > 0 && rows > spec.MaxRows {
			add("more than %d data rows", spec.MaxRows)
			break
		}
		if len(rec) != len(spec.Columns) {
			if !add("line %d: %d fields, want %d", line, len(rec), len(spec.Columns)) {
				break
			}
			continue
		}
		for i, c := range spec.Columns {
			cell := strings.TrimSpace(rec[i])
			if cell == "" {
				if c.Required && !add("line %d, column %q: required value is empty", line, c.Name) {
					return violations, csvFailure(violations)
				}
				continue
			}
			if !csvCellMatches(cell, c.Type) && !add("line %d, column %q: not a valid %s", line, c.Name, c.Type) {
				return violations, csvFailure(violations)
			}
		}
	}
	if len(violations) > 0 {
		return violations, csvFailure(violations)
	}
	return nil, nil
}

func csvFailure(violations []string) error {
	return fmt.Errorf("csv validation failed: %s", strings.Join(violations, "; "))
}

func csvCellMatches(cell, typ string) bool {
	switch typ {
	case CSVInt:
		_, err := strconv.ParseInt(cell, 10, 64)
		return err == nil
	case CSVNumber:
		_, err := strconv.ParseFloat(cell, 64)
		return err == nil
	case CSVBool:
		_, err := strconv.ParseBool(cell)
		return err == nil
	case CSVDate:
		_, err := time.Parse("2006-01-02", cell)
		return err == nil
	default:
		return true
	}
}

func columnNames(cols []CSVColumn) string {
	names := make([]string, len(cols))
	for i, c := range cols {
		names[i] = c.Name
	}
	return strings.Join(names, ",")
}
