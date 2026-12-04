package deployment

import "testing"

func TestTransportModes(t *testing.T) {
	cases := []struct {
		local                  bool
		listen, origin, prefix string
		activated, ok          bool
	}{
		{true, "127.0.0.1:8765", "http://127.0.0.1:8765", "", false, true},
		{false, "[::1]:8765", "http://[::1]:8765", "", false, true},
		{false, "0.0.0.0:8765", "http://0.0.0.0:8765", "", false, false},
		{false, "127.0.0.1:8765", "https://corpodex.example.org", "/corpodex", false, false},
		{false, "", "https://corpodex.example.org", "/corpodex", true, true},
		{false, "", "https://corpodex.example.org", "", true, true},
		{false, "", "http://corpodex.example.org", "", true, false},
		{true, "", "https://corpodex.example.org", "", true, false},
		{false, "", "https://corpodex.example.org/#x", "", true, false},
		{false, "", "https://user@corpodex.example.org", "", true, false},
		{false, "", "https://corpodex.example.org", "/../admin", true, false},
		{false, "", "https://corpodex.example.org", "/x%2fy", true, false},
		{false, "", "https://corpodex.example.org", "/x/", true, false},
		{false, "", "https://corpodex.example.org?", "", true, false},
		{false, "", "https://corpodex.example.org:", "", true, false},
	}
	for _, c := range cases {
		if e := Validate(c.local, c.listen, c.origin, c.prefix, c.activated); (e == nil) != c.ok {
			t.Errorf("%+v: %v", c, e)
		}
	}
}
func TestNoFallbackSocket(t *testing.T) {
	t.Setenv("LISTEN_PID", "0")
	t.Setenv("LISTEN_FDS", "1")
	if l, e := ActivatedListener(); e == nil {
		l.Close()
		t.Fatal("accepted foreign pid")
	}
}
