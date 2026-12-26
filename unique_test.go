package janitor_test

import (
	"fmt"
	"testing"

	"github.com/rstnk/janitor"
)

func ExampleUnique() {
	var names janitor.Unique
	for _, label := range []string{"Café", "Cafe 2", "Cafe", "Café"} {
		fmt.Println(names.Next(janitor.Clean(label)))
	}
	// Output:
	// cafe
	// cafe_2
	// cafe_3
	// cafe_4
}

func TestUnique(t *testing.T) {
	var names janitor.Unique
	for _, tt := range []struct{ name, want string }{
		{"x", "x"},
		{"x", "x_2"},
		{"x_2", "x_2_2"},
		{"x", "x_3"},
		{"_2", "_2"},
		{"", ""},
		{"", "_3"},
	} {
		if got := names.Next(tt.name); got != tt.want {
			t.Errorf("Next(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestUniqueStyles(t *testing.T) {
	for _, style := range []janitor.Case{
		janitor.Snake, janitor.Kebab, janitor.Camel, janitor.Pascal, janitor.Constant, janitor.Lower,
	} {
		c := janitor.New(janitor.Options{Case: style})
		names := janitor.Unique{Case: style}
		seen := make(map[string]bool)
		for _, label := range []string{"", "", "My Name", "myName", "My Name 2", "MY NAME"} {
			name := names.Next(c.Clean(label))
			if seen[name] || name != c.Clean(name) {
				t.Errorf("%s produced duplicate or unclean name %q", style, name)
			}
			seen[name] = true
		}
	}
}
