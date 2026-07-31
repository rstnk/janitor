package cli

import (
	"bufio"
	"flag"
	"io"
)

// GetInput handles the different types of inputs in order:
// 1. The -s flag.
// 2. Positional argument.
// 3. Piped via stdin.
func GetInput(args []string, r io.Reader) (string, error) {
	fs := flag.NewFlagSet("janitor", flag.ContinueOnError)
	s := fs.String("s", "", "string to transform")
	if err := fs.Parse(args); err != nil {
		return "", err
	}

	switch {
	case *s != "":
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
