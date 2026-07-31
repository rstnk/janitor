package transform

import "testing"

func TestTrim(t *testing.T) {
	t.Run("basic input", func(t *testing.T) {
		want := "hello"
		got := Trim(" hello ")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}

	})
}

func TestLower(t *testing.T) {
	t.Run("basic input", func(t *testing.T) {
		want := "hello"
		got := Lower("HELLO")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}

	})
}

func TestStripDiacritics(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"e acute", "café", "cafe"},
		{"u umlaut", "Müller", "Muller"},
		{"i diaeresis", "naïve", "naive"},
		{"n tilde", "piñata", "pinata"},
		{"no accents", "hello", "hello"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StripDiacritics(tt.in)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReplaceSpecial(t *testing.T) {
	t.Run("basic input", func(t *testing.T) {
		want := "_hello"
		got := ReplaceSpecial("#hello")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}

	})
}

func TestStripTrailingUnderscore(t *testing.T) {
	t.Run("basic input", func(t *testing.T) {
		want := "hello"
		got := StripTrailingUnderscore("hello_")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}

	})
}

func TestPrependUnderscore(t *testing.T) {
	t.Run("basic input", func(t *testing.T) {
		want := "_2026"
		got := PrependUnderscore("2026")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}

	})
}

func TestBoundaryUnderscore(t *testing.T) {
	t.Run("basic input", func(t *testing.T) {
		want := "x_1_a_2_y"
		got := BoundaryUnderscore("x1a2y")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

func TestClean(t *testing.T) {
	t.Run("basic input", func(t *testing.T) {
		want := "_hello_world"
		got := Clean("#HELLO WORLD")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("complex input", func(t *testing.T) {
		want := "_2026_1_st_test_2"
		got := Clean("2026*1st!test2*")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("accented input", func(t *testing.T) {
		want := "cafe_muller"
		got := Clean("Café Müller")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}
