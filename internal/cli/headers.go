package cli

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
)

func headers(in io.Reader, out io.Writer, comma rune, check bool, transform func(int, string) string) error {
	src := bufio.NewReader(in)
	var prefix bytes.Buffer
	first, _, err := src.ReadRune()
	switch {
	case errors.Is(err, io.EOF):
		return nil
	case err != nil:
		return fmt.Errorf("read header: %w", err)
	case first == '\uFEFF':
		prefix.WriteRune(first)
	default:
		if err := src.UnreadRune(); err != nil {
			return err
		}
	}

	// The CSV reader can read past the header. Keep those bytes for the body.
	var raw bytes.Buffer
	reader := csv.NewReader(io.TeeReader(src, &raw))
	reader.Comma = comma
	fields, err := reader.Read()
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("read header: %w", err)
	}
	for i, field := range fields {
		fields[i] = transform(i+1, field)
	}
	if check {
		return nil
	}

	header := raw.Next(int(reader.InputOffset()))
	if len(fields) == 0 {
		prefix.Write(header)
	} else {
		// Preserve blank lines skipped by csv.Reader.
		for bytes.HasPrefix(header, []byte("\n")) || bytes.HasPrefix(header, []byte("\r\n")) {
			size := bytes.IndexByte(header, '\n') + 1
			prefix.Write(header[:size])
			header = header[size:]
		}
		if len(fields) == 1 && fields[0] == "" {
			prefix.WriteString(`""`)
		} else {
			writer := csv.NewWriter(&prefix)
			writer.Comma = comma
			if err := writer.Write(fields); err != nil {
				return err
			}
			writer.Flush()
			if err := writer.Error(); err != nil {
				return err
			}
			prefix.Truncate(prefix.Len() - 1)
		}
		if bytes.HasSuffix(header, []byte("\r\n")) {
			prefix.WriteString("\r\n")
		} else if bytes.HasSuffix(header, []byte("\n")) {
			prefix.WriteByte('\n')
		}
	}
	_, err = io.Copy(out, io.MultiReader(&prefix, &raw, src))
	return err
}
