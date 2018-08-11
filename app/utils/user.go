package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"

	jwt "github.com/dgrijalva/jwt-go"
	"github.com/revel/revel"
)

type JWTContent struct {
	ID string
}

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

	secret := revel.Config.StringDefault("app.secret", "hello")

	revel.INFO.Println(secret)
	return token.SignedString([]byte(secret))
}

func TokenParser(tokenString string) (JWTContent, error) {
	tokenContent := JWTContent{
		ID: "-1",
	}

	if revel.DevMode {
		tokenContent.ID = "6"
		return tokenContent, nil
	}

	if tokenString == "" {
		return tokenContent, errors.New("Token not in the request header")
	}
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
		}
		return revel.Config.StringDefault("app.secret", "hello"), nil
	})

	if err != nil {
		return tokenContent, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if ok && token.Valid {
		tokenContent.ID = claims["id"].(string)
		return tokenContent, nil
	}

	return tokenContent, errors.New("unknow token error in get token method")
}
