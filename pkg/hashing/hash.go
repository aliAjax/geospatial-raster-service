package hashing

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
)

func Bytes(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func Reader(r io.Reader) (string, int64, error) {
	h := sha256.New()
	n, err := io.Copy(h, r)
	if err != nil {
		return "", n, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}
