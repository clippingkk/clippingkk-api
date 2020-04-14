package handler

import (
	"net/http"
	"testing"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/httptest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UserAuthTestSuite struct {
	suite.Suite
	app       *iris.Application
	email     string
	pwd       string
	avatarUrl string
	name      string
}

// Make sure that VariableThatShouldStartAtFive is set to five
// before each test
func (suite *UserAuthTestSuite) SetupSuite() {
	suite.app = GetApp()
	go worker.InitWorker()
	db.DB.MustExec("TRUNCATE users RESTART IDENTITY CASCADE;")
	db.Redis.FlushAll()
	suite.email = utils.RandStringRunes(18) + "@annatarhe.com"
	suite.pwd = utils.RandStringRunes(18)
	suite.avatarUrl = utils.RandStringRunes(22)
	suite.name = utils.RandStringRunes(11)
}

func TestUserTestSuite(t *testing.T) {
	suite.Run(t, new(UserAuthTestSuite))
}

func (suite *UserAuthTestSuite) TearDownSuite() {
	db.DB.Close()
	db.Redis.Close()
}

func (suite *UserAuthTestSuite) TestAuthBLoginHandler() {
	time.Sleep(time.Second)
	e := httptest.New(suite.T(), suite.app)
	result403 := e.POST("/api/auth/login").WithJSON(map[string]string{
		"email": suite.email,
		"pwd":   suite.pwd,
	}).Expect().Status(403).JSON()
	result403.Equal(output{
		Status: http.StatusForbidden,
		Msg:    "user unchecked",
		Data:   nil,
	})

	// expected := `{"status":200,"msg":"","data":{"profile":{"id":11,"name":"","email":"","avatar":""},"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpZCI6MTF9.8qi8P2TLiRk-KTg_tWtn8nNa-fJHaw9vCMXbwDvAi2Q"}}`
}

func (suite *UserAuthTestSuite) TestAuthChecked() {
	// TODO: 更新 checked
	// e := httptest.New(suite.T(), suite.app)
	// result := e.POST("/api/auth/login").WithJSON(map[string]string{
	// 	"email": suite.email,
	// 	"pwd":   suite.pwd,
	// }).Expect().Status(200).JSON()
	// result.Equal(output{
	// 	Status: http.StatusOK,
	// 	Msg:    "",
	// 	Data: model.User{
	// 		Email:   suite.email,
	// 		Pwd:     suite.pwd,
	// 		Avatar:  suite.avatarUrl,
	// 		ID:      1,
	// 		Name:    suite.name,
	// 		Checked: false,
	// 	},
	// })
}

func (suite *UserAuthTestSuite) TestAuthASignupHandler() {
	e := httptest.New(suite.T(), suite.app)

	fp := "fakefpfpfpfppfpfppfpfp"

	result := e.POST("/api/auth/signup").WithJSON(map[string]string{
		"email":     suite.email,
		"name":      suite.name,
		"pwd":       suite.pwd,
		"avatarUrl": suite.avatarUrl,
		"fp":        fp,
	}).Expect().Status(200).JSON()

	result.Equal(output{
		Status: http.StatusOK,
		Msg:    "",
		Data: model.User{
			Email:   suite.email,
			Pwd:     suite.pwd,
			Avatar:  suite.avatarUrl,
			ID:      1,
			Name:    suite.name,
			Checked: false,
		},
	})

	limit, _ := db.Redis.Get(getUserRequestLimitRedisKey(fp)).Result()

	assert.Equal(suite.T(), "1", limit)

	// expected := "{\"status\":200,\"msg\":\"\",\"data\":{\"profile\":{\"id\":22,\"name\":\"allal\",\"email\":\"hello@gmail.com\",\"avatar\":\"http://mockdomain.com/hello.jpg\"},\"token\":\"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpZCI6MjJ9.YZ-pvorJtfN3PycDzJhtgiIA6Y4NefUszkmVT16UvWE\"}}"
}
