package cli

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/rstnk/janitor"
)

const usage = `Usage: janitor [options] [string]
       janitor --headers [--tsv] [options]

Clean one string or read one name per line from stdin.

  -s, --string TEXT   Clean TEXT instead of reading stdin
  -c, --case STYLE    snake (default), kebab, camel, pascal, constant, lower
      --keep-numbers  Keep numbers with adjacent letters
      --unicode       Keep Unicode letters and digits
      --empty TEXT    Use the cleaned TEXT for names that become empty
  -u, --unique        Make names unique within the input
      --headers       Clean the first CSV record from stdin
      --tsv           Use tabs with --headers
      --check         Report changes on stderr and exit 1 if any are needed
  -h, --help          Show help
  -v, --version       Show version

Examples:
  janitor "First Name"
  janitor --case camel --unique < names.txt
  janitor --headers < input.csv > output.csv
`

type config struct {
	style       janitor.Case
	cleaner     janitor.Cleaner
	input       string
	fallback    string
	hasInput    bool
	unique      bool
	check       bool
	headerMode  bool
	tsv         bool
	showVersion bool
}

func (cfg *config) parse(args []string) error {
	var style string
	var opts janitor.Options
	fs := flag.NewFlagSet("janitor", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	setInput := func(s string) error {
		if cfg.hasInput {
			return errors.New("specify only one input string")
		}
		cfg.input, cfg.hasInput = s, true
		return nil
	}
	fs.Func("s", "", setInput)
	fs.Func("string", "", setInput)
	fs.StringVar(&style, "c", "snake", "")
	fs.StringVar(&style, "case", "snake", "")
	fs.BoolVar(&opts.KeepNumbers, "keep-numbers", false, "")
	fs.BoolVar(&opts.Unicode, "unicode", false, "")
	fs.StringVar(&cfg.fallback, "empty", "", "")
	fs.BoolVar(&cfg.unique, "u", false, "")
	fs.BoolVar(&cfg.unique, "unique", false, "")
	fs.BoolVar(&cfg.check, "check", false, "")
	fs.BoolVar(&cfg.headerMode, "headers", false, "")
	fs.BoolVar(&cfg.tsv, "tsv", false, "")
	fs.BoolVar(&cfg.showVersion, "v", false, "")
	fs.BoolVar(&cfg.showVersion, "version", false, "")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if cfg.showVersion {
		return nil
	}

	var hasFallback bool
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "empty" {
			hasFallback = true
		}
	})
	switch {
	case fs.NArg() > 1:
		return errors.New("expected one argument, quote names containing spaces")
	case cfg.hasInput && fs.NArg() > 0:
		return errors.New("cannot combine --string with a positional argument")
	case cfg.headerMode && (cfg.hasInput || fs.NArg() > 0):
		return errors.New("--headers reads only from stdin")
	case cfg.tsv && !cfg.headerMode:
		return errors.New("--tsv requires --headers")
	}
	if fs.NArg() == 1 {
		cfg.input = fs.Arg(0)
		cfg.hasInput = true
	}
	cfg.style = janitor.Case(style)
	if !cfg.style.Valid() {
		return fmt.Errorf("invalid case %q", style)
	}
	opts.Case = cfg.style
	cfg.cleaner = janitor.New(opts)
	if hasFallback {
		cfg.fallback = cfg.cleaner.Clean(cfg.fallback)
		if cfg.fallback == "" {
			return errors.New("--empty must contain a usable name")
		}
	}

	return nil
}

// Run returns 0 on success, 1 on changes in check mode or I/O errors,
// and 2 for invalid usage.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer, version string) int {
	printInfo := func(message string) int {
		if _, err := io.WriteString(stdout, message); err != nil {
			fmt.Fprintln(stderr, "janitor:", err)
			return 1
		}
		return 0
	}
	var cfg config
	if err := cfg.parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return printInfo(usage)
		}
		fmt.Fprintln(stderr, "janitor:", err)
		fmt.Fprintln(stderr, "Run janitor --help for usage.")
		return 2
	}
	if cfg.showVersion {
		return printInfo("janitor " + version + "\n")
	}

	names := janitor.Unique{Case: cfg.style}
	var dirty bool
	var reportErr error
	unit := "line"
	if cfg.headerMode {
		unit = "column"
	}
	transform := func(index int, raw string) string {
		name := cfg.cleaner.Clean(raw)
		if name == "" {
			name = cfg.fallback
		}
		if cfg.unique {
			name = names.Next(name)
		}
		if cfg.check && name != raw && reportErr == nil {
			dirty = true
			_, reportErr = fmt.Fprintf(stderr, "%s %d: %q -> %q\n", unit, index, raw, name)
		}
		return name
	}

	var err error
	switch {
	case cfg.headerMode:
		comma := ','
		if cfg.tsv {
			comma = '\t'
		}
		err = headers(stdin, stdout, comma, cfg.check, transform)
	case cfg.hasInput:
		result := transform(1, cfg.input)
		if !cfg.check {
			_, err = fmt.Fprintln(stdout, result)
		}
	default:
		err = lines(stdin, stdout, cfg.check, transform)
	}
	if err != nil {
		fmt.Fprintln(stderr, "janitor:", err)
		return 1
	}
	if dirty {
		return 1
	}
	return 0
}

func lines(in io.Reader, out io.Writer, check bool, transform func(int, string) string) error {
	reader := bufio.NewReader(in)
	for line := 1; ; line++ {
		raw, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return fmt.Errorf("read line %d: %w", line, err)
		}
		if raw == "" {
			return nil
		}
		if before, ok := strings.CutSuffix(raw, "\n"); ok {
			raw = strings.TrimSuffix(before, "\r")
		}
		result := transform(line, raw)
		if !check {
			if _, err := fmt.Fprintln(out, result); err != nil {
				return fmt.Errorf("write line %d: %w", line, err)
			}
		}
	}
}
