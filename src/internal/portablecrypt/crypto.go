// Package portablecrypt defines the CDXENC01 envelope around an ordinary ZIP.
// This is not the legacy ZipCrypto format. See docs/FORMAT_ARCHIVE.md.
package portablecrypt

import (
	"bytes"
	"corpodex/internal/auth"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
)

const MaxZIP = 128 << 20
const Magic = "CDXENC01"
const HeaderSize = 8 + 16 + 12

func Encrypted(b []byte) bool { return len(b) >= 8 && bytes.Equal(b[:8], []byte(Magic)) }
func aead(password string, header []byte) (cipher.AEAD, error) {
	key, e := auth.ArchiveKey(password, header[8:24])
	if e != nil {
		return nil, e
	}
	defer clear(key)
	block, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCM(block)
}
func Encrypt(r io.Reader, w io.Writer, password string) error {
	plain, e := io.ReadAll(io.LimitReader(r, MaxZIP+1))
	if e != nil || len(plain) > MaxZIP {
		return errors.New("ZIP trop volumineux")
	}
	defer clear(plain)
	header := make([]byte, HeaderSize)
	copy(header, Magic)
	if _, e = rand.Read(header[8:]); e != nil {
		return e
	}
	a, e := aead(password, header)
	if e != nil {
		return e
	}
	out := a.Seal(nil, header[24:], plain, header)
	if _, e = w.Write(header); e != nil {
		return e
	}
	_, e = w.Write(out)
	return e
}
func Decrypt(r io.Reader, w io.Writer, password string) error {
	header := make([]byte, HeaderSize)
	if _, e := io.ReadFull(r, header); e != nil || !Encrypted(header) {
		return errors.New("format d'archive chiffrée invalide")
	}
	a, e := aead(password, header)
	if e != nil {
		return e
	}
	data, e := io.ReadAll(io.LimitReader(r, MaxZIP+int64(a.Overhead())+1))
	if e != nil || len(data) > MaxZIP+a.Overhead() {
		return errors.New("archive trop volumineuse")
	}
	plain, e := a.Open(nil, header[24:], data, header)
	if e != nil {
		return errors.New("mot de passe incorrect ou archive altérée")
	}
	defer clear(plain)
	_, e = w.Write(plain)
	return e
}
