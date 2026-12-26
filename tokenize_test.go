package janitor

import "testing"

func TestCleanWords(t *testing.T) {
	for _, tt := range []struct {
		input string
		opts  Options
		want  string
	}{
		{"HTTPResponseCode200", Options{}, "http_response_code_200"},
		{"userID", Options{}, "user_id"},
		{"XMLHttpRequest", Options{}, "xml_http_request"},
		{"Café Müller", Options{}, "cafe_muller"},
		{"Straße Øresund Łódź Æsir Œuvre", Options{}, "strasse_oresund_lodz_aesir_oeuvre"},
		{"#HELLO WORLD", Options{}, "hello_world"},
		{"2026 Revenue ($)", Options{}, "_2026_revenue"},
		{"!!!", Options{}, ""},
		{"", Options{}, ""},
		{"a1B", Options{KeepNumbers: true}, "a1b"},
		{"a1B", Options{}, "a_1_b"},
		{"Café 東京", Options{Unicode: true}, "café_東京"},
		{"東京", Options{}, ""},
		{"ÆTHER", Options{}, "aether"},
		{"Cafe\u0301", Options{Unicode: true}, "café"},
		{"İ\u0301", Options{Unicode: true}, "í"},
		{"Straße", Options{Case: Constant, Unicode: true}, "STRASSE"},
		{"\u0301a\u0301B", Options{Unicode: true}, "á_b"},
		{"٢猫", Options{Unicode: true}, "_٢_猫"},
	} {
		if got := clean(tt.input, tt.opts); got != tt.want {
			t.Errorf("clean(%q, %+v) = %q, want %q", tt.input, tt.opts, got, tt.want)
		}
	}
}

func FuzzClean(f *testing.F) {
	for _, s := range []string{"", "XMLHttpRequest", "42 Café Müller", "a\xffb", "!!!", "a b c", "v2API", "a1B", "Straße", "İ\u0301"} {
		f.Add(s, false)
		f.Add(s, true)
	}
	f.Fuzz(func(t *testing.T, s string, preserveUnicode bool) {
		for _, style := range []Case{Snake, Kebab, Camel, Pascal, Constant, Lower} {
			for _, keep := range []bool{true, false} {
				opts := Options{Case: style, KeepNumbers: keep, Unicode: preserveUnicode}
				got := clean(s, opts)
				if again := clean(got, opts); again != got {
					t.Fatalf("clean(%q, %+v) = %q, then %q", s, opts, got, again)
				}
			}
		}
	})
}

func BenchmarkClean(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		clean("HTTPResponseCode200 Café Müller", Options{})
	}
}
