package cli

import (
	"errors"
	"strings"
	"testing"
)

func TestGetInput(t *testing.T) {
	t.Run("stdin input", func(t *testing.T) {
		want := "hello"
		got, err := GetInput(nil, strings.NewReader("hello"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("flag input", func(t *testing.T) {
		want := "hello"
		got, err := GetInput([]string{"-s", "hello"}, strings.NewReader("ignored"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("positional input", func(t *testing.T) {
		want := "hello"
		got, err := GetInput([]string{"hello"}, strings.NewReader("ignored"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("callable more than once", func(t *testing.T) {
		if _, err := GetInput([]string{"-s", "a"}, strings.NewReader("")); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if _, err := GetInput([]string{"-s", "b"}, strings.NewReader("")); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("explicit empty flag wins over stdin", func(t *testing.T) {
		want := ""
		got, err := GetInput([]string{"-s", ""}, strings.NewReader("ignored"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("flag and positional together is an error", func(t *testing.T) {
		_, err := GetInput([]string{"-s", "hello", "world"}, strings.NewReader(""))
		if !errors.Is(err, ErrConflictingInput) {
			t.Fatalf("got error %v, want %v", err, ErrConflictingInput)
		}
	})

	t.Run("empty flag and positional together is still an error", func(t *testing.T) {
		_, err := GetInput([]string{"-s", "", "world"}, strings.NewReader(""))
		if !errors.Is(err, ErrConflictingInput) {
			t.Fatalf("got error %v, want %v", err, ErrConflictingInput)
		}
	})

	t.Run("unknown flag returns error without printing usage", func(t *testing.T) {
		if _, err := GetInput([]string{"-x", "test"}, strings.NewReader("")); err == nil {
			t.Fatal("expected an error for an unknown flag")
		}
	})
}
