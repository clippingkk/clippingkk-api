package model

import (
	"crypto/rand"
	"fmt"
	"io"

	"github.com/sirupsen/logrus"
)

var table = [...]byte{'1', '2', '3', '4', '5', '6', '7', '8', '9', '0'}

// GenerateOTPKey will generate otp cache key by email or phone number or something else
func GenerateOTPKey(key string) string {
	return fmt.Sprintf("ck:otp:%s", key)
}

func GenerateRandomDigit(max int) string {
	b := make([]byte, max)
	n, err := io.ReadAtLeast(rand.Reader, b, max)
	if n != max {
		logrus.Panicln(err)
	}
	for i := 0; i < len(b); i++ {
		b[i] = table[int(b[i])%len(table)]
	}
	return string(b)
}
