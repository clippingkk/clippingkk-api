package schema

import (
	mathRand "math/rand"
)

const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func randString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letterBytes[mathRand.Int63()%int64(len(letterBytes))]
	}
	return string(b)
}
