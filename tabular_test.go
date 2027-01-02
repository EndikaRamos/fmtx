package fmtx

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

type testRow struct {
	Name  string
	Count int
}

var testColumns = []Column[testRow]{
	{Key: "name", Title: "User", Value: func(row testRow) any { return row.Name }},
	{Key: "total_count", Value: func(row testRow) any { return row.Count }},
}

func TestWriteText(t *testing.T) {
	var out strings.Builder
	rows := []testRow{{"a\tb\nc", 1}, {"z", 200}}
	if err := WriteText(&out, testColumns, rows); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "USER   TOTAL COUNT\na b c  1\nz      200\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestWriteTextRight(t *testing.T) {
	var out strings.Builder
	if err := WriteTextRight(&out, testColumns, []testRow{{"a", 1}, {"bbb", 200}}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 3 || len(lines[0]) != len(lines[1]) || len(lines[1]) != len(lines[2]) {
		t.Fatalf("columns not aligned: %q", out.String())
	}
	if !strings.HasSuffix(strings.TrimRight(lines[1], " "), "1") || !strings.HasSuffix(strings.TrimRight(lines[2], " "), "200") {
		t.Fatalf("missing values: %q", out.String())
	}
}

func TestCell(t *testing.T) {
	if got := Cell("a\t\nb\x1b\u0085c"); got != "a  b  c" {
		t.Errorf("got %q", got)
	}
}

func TestWriteCSV(t *testing.T) {
	var out strings.Builder
	rows := []testRow{{"a,b", 3}}
	if err := WriteCSV(&out, ',', testColumns, rows); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "name,total_count\r\n\"a,b\",3\r\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	out.Reset()
	if err := WriteCSVWithTitles(&out, ';', testColumns, rows); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "User;total_count\r\na,b;3\r\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestReadCSV(t *testing.T) {
	rows, err := ReadCSV(strings.NewReader("total_count,name\n3,\"a,b\"\n"), "name", "total_count")
	want := []map[string]string{{"name": "a,b", "total_count": "3"}}
	if err != nil || !reflect.DeepEqual(rows, want) {
		t.Fatalf("got %v, %v; want %v", rows, err, want)
	}
	rows, err = ReadCSVWithSeparator(strings.NewReader("total_count;name\n3;a,b\n"), ';', "name", "total_count")
	if err != nil || !reflect.DeepEqual(rows, want) {
		t.Fatalf("got %v, %v; want %v", rows, err, want)
	}
	rows, err = ReadCSV(strings.NewReader("name,total_count\n"), "name", "total_count")
	if err != nil || len(rows) != 0 {
		t.Fatalf("expected empty rows, got %v, %v", rows, err)
	}
	for _, input := range []string{"", "name\na\n", "name,name\na,b\n", "name,unknown\na,b\n", "name,total_count\na\n"} {
		if _, err := ReadCSV(strings.NewReader(input), "name", "total_count"); err == nil {
			t.Errorf("expected error for %q", input)
		}
	}
}

type failingWriter struct{}

var errWrite = errors.New("write failed")

func (failingWriter) Write([]byte) (int, error) { return 0, errWrite }

func TestWriteErrors(t *testing.T) {
	rows := []testRow{{"a", 1}}
	for _, err := range []error{
		WriteText(failingWriter{}, testColumns, rows),
		WriteTextRight(failingWriter{}, testColumns, rows),
		WriteCSV(failingWriter{}, ',', testColumns, rows),
		WriteCSVWithTitles(failingWriter{}, ',', testColumns, rows),
	} {
		if !errors.Is(err, errWrite) {
			t.Errorf("got %v, want %v", err, errWrite)
		}
	}
	duplicate := []Column[testRow]{testColumns[0], testColumns[0]}
	if err := WriteText(io.Discard, duplicate, rows); err == nil {
		t.Error("expected duplicate key error")
	}
}
