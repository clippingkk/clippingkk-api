package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
)

func Sha256Encode(pwd string) string {
	h := sha256.New()
	io.WriteString(h, pwd)
	return hex.EncodeToString(h.Sum(nil))
}
