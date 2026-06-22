package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	jwt "github.com/golang-jwt/jwt/v5"
)

type JWTContent struct {
	ID int
}
type CKStandardClaims struct {
	Id string `json:"id"`
	jwt.RegisteredClaims
}

func Sha256Encode(pwd string) string {
	h := sha256.New()
	io.WriteString(h, pwd)
	return hex.EncodeToString(h.Sum(nil))
}

// TokenGenerator will generator a jwt by user id
func TokenGenerator(id int, expireAt time.Time) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, CKStandardClaims{
		strconv.Itoa(id),
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expireAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "ck-server@" + commitID,
		},
	})

	return token.SignedString([]byte(config.GetRuntimeConfig().JwtSecret))
}

func TokenParser(tokenString string) (JWTContent, error) {
	tokenContent := JWTContent{
		ID: -1,
	}

	if tokenString == "" {
		return tokenContent, errors.New("Token not in the request header")
	}
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(config.GetRuntimeConfig().JwtSecret), nil
	})

	if err != nil {
		return tokenContent, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if ok && token.Valid {
		idStr, parsedOk := claims["id"].(string)
		if !parsedOk {
			return tokenContent, errors.New("pased failed")
		}

		id, err := strconv.Atoi(idStr)

		if err != nil {
			return tokenContent, err
		}

		tokenContent.ID = id
		return tokenContent, nil
	}

	return tokenContent, errors.New("unknow token error in get token method")
}
