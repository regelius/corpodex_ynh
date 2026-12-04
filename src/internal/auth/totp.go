package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

func NewSecret() string {
	var b [20]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	return b32.EncodeToString(b[:])
}
func Code(secret string, step int64) (string, bool) {
	b, e := b32.DecodeString(secret)
	if e != nil || len(b) < 20 || step < 0 {
		return "", false
	}
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step))
	h := hmac.New(sha1.New, b)
	h.Write(msg[:])
	sum := h.Sum(nil)
	off := sum[len(sum)-1] & 15
	n := binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", n%1000000), true
}

// Accept a one-step clock drift, but never accept a previously used step.
func VerifyTOTP(secret, code string, now time.Time, last int64) (int64, bool) {
	if len(code) != 6 {
		return 0, false
	}
	step := now.Unix() / 30
	for _, x := range []int64{step, step - 1, step + 1} {
		v, ok := Code(secret, x)
		if ok && x > last && subtle.ConstantTimeCompare([]byte(v), []byte(code)) == 1 {
			return x, true
		}
	}
	return 0, false
}
func RecoveryCodes() []string {
	out := make([]string, 10)
	for i := range out {
		v := strings.ToUpper(Random(12))
		out[i] = v[:8] + "-" + v[8:16] + "-" + v[16:]
	}
	return out
}
func RecoveryDigest(s string) string {
	return Digest(strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), "-", "")))
}
