package worker

import (
	"testing"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/mocks"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/stretchr/testify/suite"
)

type cancelWechatBindTestSuite struct {
	suite.Suite
}

// Make sure that VariableThatShouldStartAtFive is set to five
// before each test
func (s *cancelWechatBindTestSuite) SetupSuite() {
	db.InitDB()
	db.InitRedis()
	as := mocks.NewAppleService(s.T())
	InitWorker(as)
	model.InitDB()
	// db.DB.MustExec("TRUNCATE uses RESTART IDENTITY CASCADE;")
	// db.DB.MustExec("insert into users")
	// db.Redis.FlushAll()
}

func TestUserTestSuite(t *testing.T) {
	suite.Run(t, new(cancelWechatBindTestSuite))
}

func (suite *cancelWechatBindTestSuite) TearDownSuite() {
	db.DB.Close()
	db.Redis.Close()
}
