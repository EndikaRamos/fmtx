// Package fmtx provides small formatting helpers on top of fmt.
package fmtx

import (
	"fmt"
	"io"
	"os"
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
