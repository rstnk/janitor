package janitor_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/rstnk/janitor"
)

func ExampleClean() {
	fmt.Println(janitor.Clean("HTTPResponseCode200"))
	// Output: http_response_code_200
}

func ExampleNew() {
	c := janitor.New(janitor.Options{Case: janitor.Camel, Unicode: true})
	fmt.Println(c.Clean("Café Müller"))
	// Output: caféMüller
}

func TestDefaults(t *testing.T) {
	for _, c := range []janitor.Cleaner{
		{},
		janitor.New(janitor.Options{}),
		janitor.New(janitor.Options{Case: "unknown"}),
	} {
		for _, label := range []string{"A1", "Café Müller", "2026 World Cup", "!!!"} {
			if got, want := c.Clean(label), janitor.Clean(label); got != want {
				t.Errorf("Clean(%q) = %q, want %q", label, got, want)
			}
		}
	}
}

func TestConcurrentClean(t *testing.T) {
	c := janitor.New(janitor.Options{Case: janitor.Kebab})
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				if got := janitor.Clean("Café Müller"); got != "cafe_muller" {
					t.Errorf("Clean = %q", got)
					return
				}
				if got := c.Clean("Łódź Street"); got != "lodz-street" {
					t.Errorf("Cleaner.Clean = %q", got)
					return
				}
			}
		})
	}
	wg.Wait()
}
