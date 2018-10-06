package middleware

import (
	"context"
	"log"
	"net/http"

	jwt "github.com/dgrijalva/jwt-go"
	"github.com/kataras/iris"
)

// AuthMiddleware will check user token
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Do stuff here
		log.Println("auth middleware")
		ctx := context.WithValue(context.Background(), "userID", 11)
		r = r.WithContext(ctx)
		// Call the next handler, which can be another middleware in the chain, or the final handler.
		next.ServeHTTP(w, r)
	})
}

func AuthToken(ctx iris.Context) (jwtUid int64) {
	userToken := ctx.Values().Get("jwt").(*jwt.Token)
	if claims, ok := userToken.Claims.(jwt.MapClaims); ok && userToken.Valid {
		jwtUIDF := claims["id"].(float64)
		jwtUid = int64(jwtUIDF)
		return jwtUid
	}
	ctx.JSON(map[string]interface{}{
		"status": http.StatusUnauthorized,
		"msg":    "unauthorized",
		"data":   nil,
	})
	return -1
}

