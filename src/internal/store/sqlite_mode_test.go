package store

import "testing"

func TestWALVersionGuard(t *testing.T) {
	for _, c := range []struct {
		v  string
		ok bool
	}{{"3.51.2", false}, {"3.51.3", true}, {"3.52.0", false}, {"3.53.0", true}, {"3.50.7", false}, {"3.54.1", true}, {"unknown", false}} {
		if walVersionOK(c.v) != c.ok {
			t.Fatal(c)
		}
	}
}
