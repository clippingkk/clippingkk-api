package main

import (
	"io"
	"log"
	"net/http"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/config"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/db"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/handler"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/middleware"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/utils"
	"github.com/gorilla/mux"
)

func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	// A very simple health check.
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")

	// In the future we could report back on the status of our DB, or our cache
	// (e.g. Redis) by performing a simple PING, and include them in the response.
	io.WriteString(w, `{"alive": true}`)
}

func main() {
	r := mux.NewRouter().PathPrefix("/api/").Subrouter()

	commentHandler := handler.CommentHandler{}
	clippingHandler := handler.ClippingHandler{}
	authHandler := handler.AuthHandler{}

	r.Use(middleware.HttpLog)
	r.HandleFunc("/health", HealthCheckHandler).Methods(utils.HTTP_GET)
	r.HandleFunc("/auth/login", authHandler.Login).Methods(utils.HTTP_POST)
	r.HandleFunc("/auth/signup", authHandler.Signup).Methods(utils.HTTP_POST)
	r.HandleFunc("/users/{id:[0-9]+}/clippings", clippingHandler.GetByUser).Methods(utils.HTTP_GET)
	r.HandleFunc("/clippings", clippingHandler.GetIDSByUser).Methods(utils.HTTP_POST)
	r.HandleFunc("/clippings-multip", clippingHandler.MultipCreate).Methods(utils.HTTP_POST)
	r.HandleFunc("/clippings/{id:[0-9]+}/comments", commentHandler.GetByClipping).Methods(utils.HTTP_GET)
	r.HandleFunc("/comments/{id:[0-9]+}", commentHandler.Create).Methods(utils.HTTP_POST)
	r.Use(middleware.AuthMiddleware)
	db.InitDB()

	log.Println("Server running on ", config.APIPort)
	log.Fatal(http.ListenAndServe(config.APIPort, r))
}
