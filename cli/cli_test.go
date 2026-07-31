package cli

import (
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
}
