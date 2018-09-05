package middleware

import (
	"context"
	"log"
	"net/http"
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
