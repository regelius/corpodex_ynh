package portablecrypt

import (
	"bytes"
	"testing"
)

func TestEnvelope(t *testing.T) {
	p := "Laboratoire-archive!"
	var b, out bytes.Buffer
	in := []byte("PK demonstration")
	if e := Encrypt(bytes.NewReader(in), &b, p); e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(b.Bytes(), in) {
		t.Fatal("plaintext")
	}
	if e := Decrypt(bytes.NewReader(b.Bytes()), &out, p); e != nil || !bytes.Equal(out.Bytes(), in) {
		t.Fatal(e)
	}
	out.Reset()
	if e := Decrypt(bytes.NewReader(b.Bytes()), &out, "wrong-password"); e == nil || out.Len() != 0 {
		t.Fatal("bad password")
	}
	b.Bytes()[b.Len()-1] ^= 1
	if e := Decrypt(bytes.NewReader(b.Bytes()), &out, p); e == nil || out.Len() != 0 {
		t.Fatal("tampering")
	}
}
