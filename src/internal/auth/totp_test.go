package auth

import (
	"encoding/base32"
	"testing"
	"time"
)

func TestTOTP(t *testing.T) {
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))
	n := time.Unix(59, 0)
	v, _ := Code(secret, 1)
	if v != "287082" {
		t.Fatal(v)
	}
	s, ok := VerifyTOTP(secret, v, n, 0)
	if !ok || s != 1 {
		t.Fatal(s, ok)
	}
	if _, ok = VerifyTOTP(secret, v, n, 1); ok {
		t.Fatal("replay")
	}
	if _, ok = VerifyTOTP(secret, "000000", n, 0); ok {
		t.Fatal("invalid")
	}
}
