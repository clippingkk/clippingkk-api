package middleware

import (
	"context"
	"net/http"

	"github.com/clippingkk/clippingkk-api/model"
	jwt "github.com/dgrijalva/jwt-go"
	"github.com/kataras/iris/v12"
	"github.com/sirupsen/logrus"
)

// AuthMiddleware will check user token
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Do stuff here
		logrus.Println("auth middleware")
		ctx := context.WithValue(context.Background(), "userID", 11)
		r = r.WithContext(ctx)
		// Call the next handler, which can be another middleware in the chain, or the final handler.
		next.ServeHTTP(w, r)
	})
}

func AuthToken(ctx iris.Context) model.UserID {
	// if flag.Lookup("test.v") != nil {
	// 	return model.UserID(1)
	// }

	userToken := ctx.Values().Get("jwt").(*jwt.Token)
	if claims, ok := userToken.Claims.(jwt.MapClaims); ok && userToken.Valid {
		jwtUIDF := claims["id"].(float64)
		return model.UserID(jwtUIDF)
	}

	ctx.JSON(map[string]interface{}{
		"status": http.StatusUnauthorized,
		"msg":    "unauthorized",
		"data":   nil,
	})
	ctx.StatusCode(http.StatusUnauthorized)
	ctx.StopExecution()
	return -1
}
