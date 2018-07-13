package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"io"

	jwt "github.com/dgrijalva/jwt-go"
	"github.com/revel/revel"
)

func Sha256Encode(pwd string) string {
	h := sha256.New()
	io.WriteString(h, pwd)
	return hex.EncodeToString(h.Sum(nil))
}

// TokenGenerator will generator a jwt by user id
func TokenGenerator(id int64) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id": id,
	})

	return token.SignedString(revel.Config.StringDefault("app.secret", "hello"))
}
