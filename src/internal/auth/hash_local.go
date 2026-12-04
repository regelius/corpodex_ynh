//go:build localtest && cgo

package auth

/*
#cgo LDFLAGS: -l:libargon2.so.1
#include <stdint.h>
#include <stddef.h>
extern int argon2id_hash_raw(uint32_t,uint32_t,uint32_t,const void*,size_t,const void*,size_t,void*,size_t);
*/
import "C"
import "unsafe"

func derive(p, s []byte) []byte {
	out := make([]byte, 32)
	if len(p) == 0 {
		return out
	}
	if C.argon2id_hash_raw(3, 65536, 2, unsafe.Pointer(&p[0]), C.size_t(len(p)), unsafe.Pointer(&s[0]), C.size_t(len(s)), unsafe.Pointer(&out[0]), 32) != 0 {
		panic("argon2 failed")
	}
	return out
}
