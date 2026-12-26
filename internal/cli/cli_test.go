package cli

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestRun(t *testing.T) {
	for _, tt := range []struct {
		name                 string
		args                 []string
		in, out, diagnostics string
		status               int
	}{
		{"empty stdin", nil, "", "", "", 0},
		{"lines", nil, "First Name\r\n\r\nLast Name", "first_name\n\nlast_name\n", "", 0},
		{"positional", []string{"First Name"}, "ignored", "first_name\n", "", 0},
		{"end flags", []string{"--", "-First"}, "", "first\n", "", 0},
		{"empty flag", []string{"-s", ""}, "ignored", "\n", "", 0},
		{"long aliases", []string{"--case", "kebab", "--string", "Last Name"}, "", "last-name\n", "", 0},
		{"short aliases", []string{"-s", "Last Name", "-c", "pascal"}, "", "LastName\n", "", 0},
		{"numbers", []string{"--keep-numbers", "col2"}, "", "col2\n", "", 0},
		{"unicode", []string{"--unicode", "Café"}, "", "café\n", "", 0},
		{"camel duplicates", []string{"--unique", "--case", "camel"}, "First Name\nFirst Name\n", "firstName\nfirstName2\n", "", 0},
		{"fallback and duplicates", []string{"-u", "--empty", "New Name"}, "\n!\nNew Name\n", "new_name\nnew_name_2\nnew_name_3\n", "", 0},
		{"clean check", []string{"--check"}, "name\r\nlast_name", "", "", 0},
		{"dirty check", []string{"--check", "--unique"}, "name\nName\nAge", "", "line 2: \"Name\" -> \"name_2\"\nline 3: \"Age\" -> \"age\"\n", 1},
		{"single check", []string{"--check", "Last Name"}, "", "", "line 1: \"Last Name\" -> \"last_name\"\n", 1},
		{"csv", []string{"--headers", "-u"}, "A,A\n1,2\n", "a,a_2\n1,2\n", "", 0},
		{"tsv check", []string{"--headers", "--tsv", "--check"}, "a\tB\nX\tY\n", "", "column 2: \"B\" -> \"b\"\n", 1},
		{"version", []string{"--version"}, "", "janitor test\n", "", 0},
		{"short version", []string{"-v"}, "", "janitor test\n", "", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out, diagnostics strings.Builder
			status := Run(tt.args, strings.NewReader(tt.in), &out, &diagnostics, "test")
			if status != tt.status || out.String() != tt.out || diagnostics.String() != tt.diagnostics {
				t.Fatalf("got (%d, %q, %q), want (%d, %q, %q)", status, out.String(), diagnostics.String(), tt.status, tt.out, tt.diagnostics)
			}
		})
	}
}

func TestHelp(t *testing.T) {
	for _, arg := range []string{"-h", "--help"} {
		var out, diagnostics strings.Builder
		status := Run([]string{arg}, nil, &out, &diagnostics, "")
		if status != 0 || !strings.Contains(out.String(), "Usage: janitor") || diagnostics.Len() > 0 {
			t.Errorf("%s returned %d, stdout %q, stderr %q", arg, status, out.String(), diagnostics.String())
		}
	}
}

func TestInvalidUsage(t *testing.T) {
	for _, args := range [][]string{
		{"-s", "", "x"}, {"--string=x", "y"}, {"x", "y"}, {"--bad"},
		{"--string=x", "-s", "y"}, {"-s", "", "-s", ""},
		{"-c"}, {"--case="}, {"--case", "bad"}, {"--empty", "!"}, {"--empty="},
		{"--headers", "x"}, {"--headers", "-s", ""}, {"--tsv"},
	} {
		var out, diagnostics strings.Builder
		status := Run(args, nil, &out, &diagnostics, "")
		if status != 2 || out.Len() != 0 || diagnostics.Len() == 0 {
			t.Errorf("%q returned %d, stdout %q, stderr %q", args, status, out.String(), diagnostics.String())
		}
	}
}

func TestLongLine(t *testing.T) {
	input := strings.Repeat("a", 128*1024)
	var out strings.Builder
	if status := Run(nil, strings.NewReader(input+"\nB"), &out, io.Discard, ""); status != 0 || out.String() != input+"\nb\n" {
		t.Fatalf("status %d, output length %d", status, out.Len())
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestIOErrors(t *testing.T) {
	for _, tt := range []struct {
		args   []string
		input  io.Reader
		output io.Writer
		want   string
	}{
		{nil, iotest.ErrReader(errors.New("read failed")), io.Discard, "read failed"},
		{nil, strings.NewReader("Name\n"), brokenWriter{}, "write failed"},
		{[]string{"Name"}, nil, brokenWriter{}, "write failed"},
		{[]string{"--help"}, nil, brokenWriter{}, "write failed"},
		{[]string{"--headers"}, strings.NewReader("A,B\n"), brokenWriter{}, "write failed"},
	} {
		var diagnostics strings.Builder
		status := Run(tt.args, tt.input, tt.output, &diagnostics, "")
		if status != 1 || !strings.Contains(diagnostics.String(), tt.want) {
			t.Errorf("%q returned %d, stderr %q, want 1 and %q", tt.args, status, diagnostics.String(), tt.want)
		}
	}
}

func TestFailedCheckReport(t *testing.T) {
	var out strings.Builder
	status := Run([]string{"--check"}, strings.NewReader("Name\n"), &out, brokenWriter{}, "")
	if status != 1 || out.Len() > 0 {
		t.Fatalf("status %d, output %q", status, out.String())
	}
}
