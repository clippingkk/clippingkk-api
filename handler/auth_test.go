package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
)

func TestAuthLoginHandler(t *testing.T) {
	req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer([]byte(`{"email": "hello@gmail.com"}`)))
	rr := httptest.NewRecorder()
	r := mux.NewRouter()

	r.HandleFunc("/auth/login", Login).Methods("POST")

	r.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK { //Must be 404
		t.Errorf("Status code differs. Expected %d \n. Got %d", http.StatusNotFound, status)
	}

	expected := `{"status":200,"msg":"","data":{"profile":{"id":11,"name":"","email":"","avatar":""},"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpZCI6MTF9.8qi8P2TLiRk-KTg_tWtn8nNa-fJHaw9vCMXbwDvAi2Q"}}`

	assert.Equal(t, expected, rr.Body.String(), "Response body differs")
}
