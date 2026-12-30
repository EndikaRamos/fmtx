// Package fmtx provides small formatting helpers on top of fmt.
package fmtx

import (
	"fmt"
	"io"
	"os"
	"encoding/json"
	"strings"
	"text/tabwriter"
)

// Eprint writes a to os.Stderr using default formats.
func Eprint(a ...any) (int, error) {
	return fmt.Fprint(os.Stderr, a...)
}

// Eprintln writes a to os.Stderr using default formats and a trailing newline.
func Eprintln(a ...any) (int, error) {
	return fmt.Fprintln(os.Stderr, a...)
}

// Eprintf formats according to a format specifier and writes to os.Stderr.
func Eprintf(format string, a ...any) (int, error) {
	return fmt.Fprintf(os.Stderr, format, a...)
}

// Printfln formats and writes to os.Stdout with a trailing newline.
func Printfln(format string, a ...any) (int, error) {
	return fmt.Printf(format+"\n", a...)
}

// Fprintfln formats and writes to w with a trailing newline.
func Fprintfln(w io.Writer, format string, a ...any) (int, error) {
	return fmt.Fprintf(w, format+"\n", a...)
}

// WrapError wraps err with additional context.
func WrapError(context string, err error) error {
	return fmt.Errorf("%s: %w", context, err)
}

// FprintJSON writes indented JSON to w followed by a newline.
func FprintJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// PrintJSON writes indented JSON to os.Stdout followed by a newline.
func PrintJSON(v any) error {
	return FprintJSON(os.Stdout, v)
}

// NewTabWriter creates a tabwriter with two spaces of padding.
func NewTabWriter(w io.Writer) *tabwriter.Writer {
	return tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
}

// TabRow writes a row of tab-separated values followed by a newline.
func TabRow(w *tabwriter.Writer, cols ...any) (int, error) {
	var row strings.Builder
	for i, col := range cols {
		if i > 0 {
			row.WriteByte('\t')
		}
		fmt.Fprint(&row, col)
	}
	return fmt.Fprintln(w, row.String())
}