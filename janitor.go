// Package janitor converts labels into consistently formatted names.
package janitor

// Case selects how to join and capitalize words.
type Case string

const (
	Snake    Case = "snake"    // first_name
	Kebab    Case = "kebab"    // first-name
	Camel    Case = "camel"    // firstName
	Pascal   Case = "pascal"   // FirstName
	Constant Case = "constant" // FIRST_NAME
	Lower    Case = "lower"    // first name
)

// Valid reports whether c names a supported style.
func (c Case) Valid() bool {
	switch c {
	case Snake, Kebab, Camel, Pascal, Constant, Lower:
		return true
	}
	return false
}

func (c Case) separator() string {
	switch c {
	case Kebab:
		return "-"
	case Lower:
		return " "
	case Camel, Pascal:
		return ""
	default:
		return "_"
	}
}

// Options configures how a Cleaner interprets and formats words.
type Options struct {
	Case        Case // Defaults to Snake.
	Unicode     bool // Preserve Unicode letters, accents and digits.
	KeepNumbers bool // Keep adjacent letters and digits in the same word.
}

// Cleaner is safe for concurrent use. Its zero value uses ASCII snake case.
type Cleaner struct {
	opts Options
}

// New returns a cleaner with the given options. An unrecognized case uses
// Snake. Use Case.Valid to validate user input before constructing a cleaner.
func New(opts Options) Cleaner {
	if !opts.Case.Valid() {
		opts.Case = Snake
	}
	return Cleaner{opts: opts}
}

// Clean converts a label to ASCII snake case. It returns an empty string
// when the label contains no usable words.
func Clean(s string) string {
	return clean(s, Options{Case: Snake})
}

// Clean converts a label using the cleaner's options.
func (c Cleaner) Clean(s string) string {
	return clean(s, c.opts)
}
