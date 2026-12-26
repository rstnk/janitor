# Janitor

Janitor turns labels into consistent names. Use it on a single string, a stream
of lines, or the header of a CSV or TSV file. The same cleaner is available as
a Go package.

```console
$ janitor "HTTPResponseCode200"
http_response_code_200
$ janitor -c camel "Café Müller"
cafeMuller
$ printf 'First Name\nFirst-Name\n!!!\n' | janitor --unique --empty column
first_name
first_name_2
column
```

## Install

From this checkout with Go 1.26.2 or later, run one of these commands.

```sh
make build                 # Build ./bin/janitor
make install               # Install in ~/.local/bin
go install ./cmd/janitor   # Install in the Go bin directory
```

To choose a different directory, use `make install INSTALL_DIR=/absolute/path`.
Make sure the installation directory is on your `PATH`.

## Clean names

```sh
janitor [options] [string]
janitor -s "First Name"
janitor -- "-leading-dash"
janitor < names.txt > cleaned.txt
```

Put flags before the positional string. Quote multiword inputs. Pass one
string with either a positional argument or `-s` (`--string`). Both forms
take precedence over stdin, including an explicit empty string.

With no string, Janitor reads stdin and writes one result per line in order.
It accepts LF, CRLF, lines longer than 64 KiB, and a final line without a
newline. Blank lines produce blank results by default. Empty stdin produces
no output.

### Choose a naming style

Use `-c` or `--case` to choose how Janitor joins words.

| Style | Result for `HTTPResponse Code 200` |
| --- | --- |
| `snake` (default) | `http_response_code_200` |
| `kebab` | `http-response-code-200` |
| `camel` | `httpResponseCode200` |
| `pascal` | `HttpResponseCode200` |
| `constant` | `HTTP_RESPONSE_CODE_200` |
| `lower` | `http response code 200` |

Janitor splits words at punctuation, whitespace, changes from lowercase to
uppercase, and acronym boundaries such as `XMLHttp`. It drops leading and
trailing separators. For snake, constant, camel, and Pascal styles, a leading
digit gets an underscore, as in `_2026_world_cup`. Kebab and lower allow
leading digits.

- `--keep-numbers` keeps adjacent letters and digits together. By default
  `col2` becomes `col_2`. With this flag it stays `col2`.
- `--unicode` preserves Unicode letters, marks attached to words, and digits.
  It uses NFC normalization. For example, `Café 東京` becomes `café_東京`.
  The default produces ASCII, removes Latin accents, and converts common
  letters such as `ß`, `ø`, `ł`, and `æ` to `ss`, `o`, `l`, and `ae`.
  Other unsupported letters act as separators. `東京` alone becomes empty
  in ASCII mode.

### Handle empty and duplicate names

`--empty TEXT` supplies a replacement for empty results. Janitor cleans it
with the same options and rejects it if it is still empty.

`-u` or `--unique` tracks names for this invocation after cleaning and
replacement. The first occurrence keeps its name. Later occurrences get the
next unused suffix starting at 2, using the selected style's separator.

```console
$ printf 'Café\nCafe 2\nCafe\nCafe\n' | janitor -u
cafe
cafe_2
cafe_3
cafe_4
```

Generated names are reserved too. For example, `A`, `A`, `A 2` produces
`a`, `a_2`, `a_2_2`. Combine `--unique` with `--empty column` to give every
blank column a usable name. Only unique mode retains previously emitted names.

## Clean CSV and TSV headers

```sh
janitor --headers --empty column --unique < input.csv > output.csv
janitor --headers --tsv -c camel < input.tsv > output.tsv
```

Janitor parses the first nonblank record, including quoted delimiters and
multiline fields. It rewrites the header, preserving the UTF-8 byte order
mark, leading blank lines, and header line ending. It copies the remaining
bytes unchanged, without validating data rows. Use a separate output file
to avoid truncating your input with shell redirection.

```console
$ printf '"Last, First",Amount ($),Amount\n"Doe, Jane",20,30\n' | janitor --headers -u
last_first,amount,amount_2
"Doe, Jane",20,30
```

## Check names

`--check` writes suggested changes to stderr and leaves stdout empty.
It uses the same options as cleaning. With `--headers`, it checks only
the header and reports column numbers.

```console
$ printf 'first_name\nLast Name\n' | janitor --check
line 2: "Last Name" -> "last_name"
```

Exit status is 0 for success, 1 for changes needed in check mode or a
processing error, and 2 for invalid arguments. A stream can contain partial
output if a later read or write fails. Use `-h` or `--help` for usage and
`-v` or `--version` for the build version.

## Go package

```go
import "github.com/rstnk/janitor"

name := janitor.Clean("First Name") // first_name

cleaner := janitor.New(janitor.Options{
    Case:    janitor.Camel,
    Unicode: true,
})
label := cleaner.Clean("Café Müller") // caféMüller

names := janitor.Unique{Case: janitor.Camel}
first := names.Next(label)  // caféMüller
second := names.Next(label) // caféMüller2
```

The zero-value `Cleaner` uses ASCII snake case. Cleaners are safe for
concurrent use. Check external style names with `janitor.Case(style).Valid()`.
`New` defaults to snake case for unknown styles. Keep a separate `Unique` per
collection and call `Next` in input order.

## Migrating from the single-string CLI

- Stdin now processes every line. Use `head -n 1` upstream for just the first.
- Extra positional arguments are errors. Explicit `-s` still works.
- `#Hello` becomes `hello`, `firstName` becomes `first_name`, and
  `HTTPServer` becomes `http_server`. Review existing names with `--check`.
- The command moved to `./cmd/janitor`. Replace imports of the previous
  `transform` package with the root package and use `janitor.Clean` or
  `janitor.New`. The previous CLI and individual transformation helpers
  have been removed.

## Development

```sh
make help
make test
make lint
go vet ./...
go test -race ./...
go test -fuzz=FuzzClean -fuzztime=30s .
go test -bench=. -benchmem .
make modernize             # Preview go fix changes
```
