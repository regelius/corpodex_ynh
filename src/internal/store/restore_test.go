package store

import "testing"

func TestStrictJSON(t *testing.T) {
	for _, s := range []string{`{"a":1,"a":2}`, `{"a":[{"b":1,"b":2}]}`, `{"a":1} {}`, `{"a":`} {
		var o Obj
		if strictJSON([]byte(s), &o) == nil {
			t.Errorf("accepted %s", s)
		}
	}
	var o Obj
	if e := strictJSON([]byte(`{"a":[{"b":1}],"c":2}`), &o); e != nil {
		t.Fatal(e)
	}
}
