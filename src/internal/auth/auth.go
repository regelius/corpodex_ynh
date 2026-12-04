package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"
)

func Random(n int) string {
	b := make([]byte, n)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func Hash(p string) (string, error) {
	if len(p) < 12 || len(p) > 256 {
		return "", errors.New("mot de passe : 12 à 256 octets")
	}
	s := Random(16)
	b, _ := hex.DecodeString(s)
	return s + ":" + hex.EncodeToString(derive([]byte(p), b)), nil
}
func Verify(p, h string) bool {
	if len(p) < 12 || len(p) > 256 {
		return false
	}
	a, b, ok := strings.Cut(h, ":")
	s, e := hex.DecodeString(a)
	v, f := hex.DecodeString(b)
	if !ok || e != nil || f != nil || len(s) != 16 || len(v) != 32 {
		return false
	}
	return subtle.ConstantTimeCompare(v, derive([]byte(p), s)) == 1
}
func Digest(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

// ArchiveKey derives an independent key with a fresh archive-specific salt.
func ArchiveKey(password string, salt []byte) ([]byte, error) {
	if len(password) < 12 || len(password) > 256 || len(salt) != 16 {
		return nil, errors.New("mot de passe d'archive : 12 à 256 octets")
	}
	return derive([]byte(password), salt), nil
}
