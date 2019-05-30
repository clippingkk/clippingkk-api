package handler

import (
	"testing"

	"github.com/kataras/iris/httptest"
)

func TestAuthLoginHandler(t *testing.T) {
	app := GetApp()
	e := httptest.New(t, app)
	e.POST("/api/auth/login").WithJSON(map[string]string{
		"email": "hello@annatarhe.com",
	}).Expect().Status(200).JSON()

	// expected := `{"status":200,"msg":"","data":{"profile":{"id":11,"name":"","email":"","avatar":""},"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpZCI6MTF9.8qi8P2TLiRk-KTg_tWtn8nNa-fJHaw9vCMXbwDvAi2Q"}}`
}

func TestAuthSignupHandler(t *testing.T) {
	app := GetApp()
	e := httptest.New(t, app)

	e.POST("/api/auth/signup").WithJSON(map[string]string{
		"email": "hello@gmail.com", "name": "allal", "pwd": "pwdpwd", "avatarUrl": "http://mockdomain.com/hello.jpg",
	}).Expect().Status(200).JSON()

	// expected := "{\"status\":200,\"msg\":\"\",\"data\":{\"profile\":{\"id\":22,\"name\":\"allal\",\"email\":\"hello@gmail.com\",\"avatar\":\"http://mockdomain.com/hello.jpg\"},\"token\":\"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpZCI6MjJ9.YZ-pvorJtfN3PycDzJhtgiIA6Y4NefUszkmVT16UvWE\"}}"
}
