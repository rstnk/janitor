package cli

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestHeaders(t *testing.T) {
	body := strings.Repeat("1,2\r\n", 3000) + "invalid\"row\nlast"
	for _, tc := range []struct {
		name        string
		comma       rune
		input, want string
	}{
		{"csv", ',', "\"a,b\",\"c\"\"d\"\r\n" + body, "\"A,B\",\"C\"\"D\"\r\n" + body},
		{"tsv", '\t', "\"a\tb\"\tc\n1\t2", "\"A\tB\"\tC\n1\t2"},
		{"multiline", ',', "\"a\nb\",c\n1,2", "\"A\nB\",C\n1,2"},
		{"bom", ',', "\xef\xbb\xbf\"a\",b", "\xef\xbb\xbfA,B"},
		{"empty field", ',', "\"\"\n1", "\"\"\n1"},
		{"blank lines", ',', "\n\r\na,b\n", "\n\r\nA,B\n"},
		{"empty", ',', "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := headers(strings.NewReader(tc.input), &out, tc.comma, false, func(_ int, field string) string {
				return strings.ToUpper(field)
			})
			if err != nil || out.String() != tc.want {
				t.Fatalf("got %.80q, %v, want %.80q", out.String(), err, tc.want)
			}
		})
	}
}

func TestHeadersCheck(t *testing.T) {
	var out bytes.Buffer
	column := 0
	err := headers(strings.NewReader("a,b\n1,2"), &out, ',', true, func(index int, field string) string {
		column++
		if index != column || field != []string{"a", "b"}[column-1] {
			t.Fatalf("unexpected field %d %q", index, field)
		}
		return strings.ToUpper(field)
	})
	if err != nil || column != 2 || out.Len() != 0 {
		t.Fatalf("got %d columns, output %q, error %v", column, out.String(), err)
	}
}

func TestCheckShortHeaderDoesNotWaitForBody(t *testing.T) {
	in := iotest.TimeoutReader(strings.NewReader("a\n"))
	err := headers(in, io.Discard, ',', true, func(_ int, field string) string { return field })
	if err != nil {
		t.Fatal(err)
	}
}

func TestHeadersErrors(t *testing.T) {
	failure := errors.New("I/O failure")
	for _, tc := range []struct {
		name string
		in   io.Reader
		out  io.Writer
		want error
	}{
		{"parse", strings.NewReader("\"unfinished"), io.Discard, csv.ErrQuote},
		{"short read", iotest.TimeoutReader(strings.NewReader("a")), io.Discard, iotest.ErrTimeout},
		{"read", iotest.ErrReader(failure), io.Discard, failure},
		{"body", io.MultiReader(strings.NewReader("a,b\n1"), iotest.ErrReader(failure)), io.Discard, failure},
		{"write", strings.NewReader("a,b\n"), headerErrorWriter{failure}, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := headers(tc.in, tc.out, ',', false, func(_ int, field string) string { return field })
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

type headerErrorWriter struct{ err error }

func (w headerErrorWriter) Write([]byte) (int, error) { return 0, w.err }
