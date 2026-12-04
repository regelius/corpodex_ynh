package store

import (
	"encoding/json"
	"testing"
)

func FuzzDecodeRequest(f *testing.F) {
	for _, s := range []string{`{}`, `{"title":"abc","rev":1}`, `{"a":{"b":2}}`, `{"a":1,"\u0061":2}`, `null`, `[]`, `{"a":[]}{}`, `{"a":1e9999}`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 64<<10 {
			t.Skip()
		}
		o, err := DecodeRequest(b)
		if err != nil {
			return
		}
		if o == nil || !json.Valid(b) {
			t.Fatal("accepted invalid object")
		}
		canonical, e := json.Marshal(o)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = DecodeRequest(canonical); e != nil {
			t.Fatal(e)
		}
	})
}
