package handler

import (
	"testing"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/httptest"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/suite"
)

type MpHandlerTestSuite struct {
	suite.Suite
	app *iris.Application
}

// Make sure that VariableThatShouldStartAtFive is set to five
// before each test
func (suite *MpHandlerTestSuite) SetupSuite() {
	suite.app = GetApp()
	go worker.InitWorker()
	db.DB.MustExec("TRUNCATE users RESTART IDENTITY CASCADE;")
	db.Redis.FlushAll()
	// suite.name = utils.RandStringRunes(11)
}

func TestMPTestSuite(t *testing.T) {
	suite.Run(t, new(MpHandlerTestSuite))
}

func (suite *MpHandlerTestSuite) TearDownSuite() {
	db.DB.Close()
	db.Redis.Close()
}

func (suite *MpHandlerTestSuite) TestMpLoginSuite() {
	time.Sleep(time.Second)
	e := httptest.New(suite.T(), suite.app)
	result := e.POST("/api/mp/qrcode").WithJSON(map[string]string{})
	logrus.Println(result)
}
