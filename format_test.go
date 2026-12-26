package janitor

import "testing"

func TestCleanStyles(t *testing.T) {
	for _, tt := range []struct {
		style Case
		want  string
	}{
		{Snake, "_2_http_servers"},
		{Kebab, "2-http-servers"},
		{Camel, "_2HttpServers"},
		{Pascal, "_2HttpServers"},
		{Constant, "_2_HTTP_SERVERS"},
		{Lower, "2 http servers"},
	} {
		if got := clean("2 HTTPServers", Options{Case: tt.style}); got != tt.want {
			t.Errorf("case %q = %q, want %q", tt.style, got, tt.want)
		}
	}
	if got := clean("HTTPResponse", Options{Case: Camel}); got != "httpResponse" {
		t.Errorf("camel = %q, want httpResponse", got)
	}
}
