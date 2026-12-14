// Package sealed protects scheduled copies. Manual database exports remain SQLite.
package sealed

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"golang.org/x/crypto/scrypt"
)

const magic = "XSENC1"

func aead(pass string, salt []byte) (cipher.AEAD, error) {
	if len(pass) < 20 {
		return nil, errors.New("use at least 20 characters for XS_BACKUP_KEY")
	}
	k, e := scrypt.Key([]byte(pass), salt, 65536, 8, 1, 32)
	if e != nil {
		return nil, e
	}
	b, e := aes.NewCipher(k)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCM(b)
}
func Seal(data []byte, key string) ([]byte, error) {
	hdr := make([]byte, 34)
	copy(hdr, magic)
	rand.Read(hdr[6:])
	a, e := aead(key, hdr[6:22])
	if e != nil {
		return nil, e
	}
	return a.Seal(hdr, hdr[22:], data, hdr), nil
}
func Open(data []byte, key string) ([]byte, error) {
	if len(data) < 50 || string(data[:6]) != magic {
		return nil, errors.New("invalid archive")
	}
	a, e := aead(key, data[6:22])
	if e != nil {
		return nil, e
	}
	return a.Open(nil, data[22:34], data[34:], data[:34])
}
