package fmtx

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"unicode"
)

// Column defines a field by its key, optional display title and value.
type Column[T any] struct {
	Key   string
	Title string
	Value func(row T) any
}

// NewTabWriterRight creates a right-aligned tabwriter with two spaces of padding.
func NewTabWriterRight(w io.Writer) *tabwriter.Writer {
	return tabwriter.NewWriter(w, 0, 0, 2, ' ', tabwriter.AlignRight)
}

// WriteText writes an aligned text table with uppercase titles.
func WriteText[T any](w io.Writer, columns []Column[T], rows []T) error {
	return writeText(NewTabWriter(w), false, columns, rows)
}

// WriteTextRight writes a text table with right-aligned columns.
func WriteTextRight[T any](w io.Writer, columns []Column[T], rows []T) error {
	return writeText(NewTabWriterRight(w), true, columns, rows)
}

func writeText[T any](w *tabwriter.Writer, right bool, columns []Column[T], rows []T) error {
	if err := validateColumns(columns); err != nil {
		return err
	}
	cells := make([]any, len(columns))
	if right {
		cells = append(cells, "")
	}
	for i, column := range columns {
		title := column.Title
		if title == "" {
			title = strings.ReplaceAll(column.Key, "_", " ")
		}
		cells[i] = Cell(strings.ToUpper(title))
	}
	if _, err := TabRow(w, cells...); err != nil {
		return err
	}
	for _, row := range rows {
		for i, column := range columns {
			cells[i] = Cell(column.Value(row))
		}
		if _, err := TabRow(w, cells...); err != nil {
			return err
		}
	}
	return w.Flush()
}

// Cell formats a value and replaces control characters with spaces.
func Cell(value any) string {
	return strings.Map(func(char rune) rune {
		if unicode.IsControl(char) {
			return ' '
		}
		return char
	}, fmt.Sprint(value))
}

// WriteCSV writes column keys and values as CSV with CRLF line endings.
func WriteCSV[T any](w io.Writer, separator rune, columns []Column[T], rows []T) error {
	return writeCSV(w, separator, columns, rows, false)
}

// WriteCSVWithTitles writes CSV using display titles, falling back to keys.
func WriteCSVWithTitles[T any](w io.Writer, separator rune, columns []Column[T], rows []T) error {
	return writeCSV(w, separator, columns, rows, true)
}

func writeCSV[T any](w io.Writer, separator rune, columns []Column[T], rows []T, titles bool) error {
	if err := validateColumns(columns); err != nil {
		return err
	}
	writer := csv.NewWriter(w)
	writer.Comma = separator
	writer.UseCRLF = true
	cells := make([]string, len(columns))
	for i, column := range columns {
		cells[i] = column.Key
		if titles && column.Title != "" {
			cells[i] = column.Title
		}
	}
	if err := writer.Write(cells); err != nil {
		return err
	}
	for _, row := range rows {
		for i, column := range columns {
			cells[i] = fmt.Sprint(column.Value(row))
		}
		if err := writer.Write(cells); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

// ReadCSV reads comma-separated rows by their expected column keys, in any order.
func ReadCSV(r io.Reader, keys ...string) ([]map[string]string, error) {
	return ReadCSVWithSeparator(r, ',', keys...)
}

// ReadCSVWithSeparator reads CSV using a custom separator and expected column keys.
func ReadCSVWithSeparator(r io.Reader, separator rune, keys ...string) ([]map[string]string, error) {
	if err := validateKeys(keys); err != nil {
		return nil, err
	}
	reader := csv.NewReader(r)
	reader.Comma = separator
	head, err := reader.Read()
	if err != nil {
		return nil, err
	}
	if err := validateKeys(head); err != nil {
		return nil, err
	}
	if len(head) != len(keys) {
		return nil, fmt.Errorf("expected columns %v, got %v", keys, head)
	}
	expected := make(map[string]bool, len(keys))
	for _, key := range keys {
		expected[key] = true
	}
	for _, key := range head {
		if !expected[key] {
			return nil, fmt.Errorf("unknown column key %q", key)
		}
	}
	rows := make([]map[string]string, 0)
	for {
		record, err := reader.Read()
		if err == io.EOF {
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		row := make(map[string]string, len(head))
		for i, key := range head {
			row[key] = record[i]
		}
		rows = append(rows, row)
	}
}

func validateColumns[T any](columns []Column[T]) error {
	keys := make([]string, len(columns))
	for i, column := range columns {
		if column.Value == nil {
			return fmt.Errorf("column %q has no value function", column.Key)
		}
		keys[i] = column.Key
	}
	return validateKeys(keys)
}

func validateKeys(keys []string) error {
	if len(keys) == 0 {
		return fmt.Errorf("no column keys")
	}
	seen := make(map[string]bool, len(keys))
	for _, key := range keys {
		if key == "" {
			return fmt.Errorf("empty column key")
		}
		if seen[key] {
			return fmt.Errorf("duplicate column key %q", key)
		}
		seen[key] = true
	}
	return nil
}
