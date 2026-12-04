//go:build !localtest

package auth

import "golang.org/x/crypto/argon2"

func derive(p, s []byte) []byte { return argon2.IDKey(p, s, 3, 64*1024, 2, 32) }
