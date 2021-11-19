package schema

import (
	"context"
	"testing"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/stretchr/testify/suite"
)

type miscTestSuite struct {
	suite.Suite
}

func (suite *miscTestSuite) SetupSuite() {
	db.InitRedis()
	db.Redis.FlushAll(context.Background())
	go worker.InitWorker()
	db.InitDB()
}

func (suite *miscTestSuite) TestComments() {
}

func (s *miscTestSuite) TearDownSuite() {
	// db.DB.MustExec("delete from clippings where data_id = $1", s.c1.DataID)
	db.Clean()
}

func TestMiscTestSuite(t *testing.T) {
	suite.Run(t, new(miscTestSuite))
}
