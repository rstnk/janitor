package cli

import (
	"bufio"
	"errors"
	"flag"
	"io"
)

// ErrConflictingInput is returned when both the -s flag and a
// positional argument are given, since it's ambiguous which one
// the caller meant to use.
var ErrConflictingInput = errors.New("cannot specify both -s flag and a positional argument")

// GetInput handles the different types of inputs in order:
// 1. The -s flag (even if given an empty value).
// 2. Positional argument.
// 3. Piped via stdin.
func GetInput(args []string, r io.Reader) (string, error) {
	fs := flag.NewFlagSet("janitor", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // caller reports the returned error itself
	s := fs.String("s", "", "string to transform")
	if err := fs.Parse(args); err != nil {
		return "", err
	}

	sSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "s" {
			sSet = true
		}
	})

	switch {
	case sSet && fs.NArg() > 0:
		return "", ErrConflictingInput
	case sSet:
		return *s, nil
	case fs.NArg() > 0:
		return fs.Arg(0), nil
	default:
		scanner := bufio.NewScanner(r)
		if scanner.Scan() {
			return scanner.Text(), nil
		}
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", nil
	}
}
