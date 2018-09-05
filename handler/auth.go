package handler

import (
	"io"
	"log"
	"net/http"
)

func Login(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID")
	log.Println(userID)
	io.WriteString(w, `{"status": "ok"}`)
}
