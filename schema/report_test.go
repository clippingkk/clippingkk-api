package schema

import (
	"context"
	"math/rand"
	"testing"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/mocks"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type reportTestSuite struct {
	suite.Suite
	uid int
	c1  model.Clipping
}

func (s *reportTestSuite) SetupSuite() {
	db.InitRedis()
	db.Redis.FlushAll(context.Background())
	as := mocks.NewAppleService(s.T())
	go worker.InitWorker(as)
	db.InitDB()
	model.InitDB()
	ws := &mocks.WechatService{}

	s.uid = rand.Intn(1 << 10)

	ws.On("MsgCheck", mock.Anything).Return(true, nil)
	wechatService = ws

	c1 := model.Clipping{
		Title:     randString(11),
		Content:   randString(91),
		BookID:    "1",
		PageAt:    "#111",
		DataID:    randString(11),
		Visible:   true,
		CreatedBy: s.uid,
		Sequence:  1,
	}
	db.DB.MustExec("delete from clippings where data_id = $1", s.c1.DataID)

	c1.Create()
	s.c1 = c1
}

func (suite *reportTestSuite) TestReport() {
	q := &QueryResolver{}
	ctx := context.WithValue(context.Background(), "userId", suite.uid)

	reportResponse, err := q.ReportYearly(
		ctx,
		reportYearlyArgs{
			Year: int32(time.Now().Year()),
			Uid:  int32(suite.uid),
		},
	)
	assert.Nil(suite.T(), err)
	bs, err := reportResponse.Books(ctx)
	assert.Len(suite.T(), bs, 1)
	assert.Equal(suite.T(), "1", bs[0].DoubanID())

	reportResponse2, err := q.ReportYearly(
		ctx,
		reportYearlyArgs{
			Year: int32(time.Now().Year()),
			Uid:  int32(suite.uid),
		},
	)
	assert.Nil(suite.T(), err)
	bs2, err := reportResponse2.Books(ctx)
	assert.Nil(suite.T(), err)
	assert.Equal(suite.T(), "1", bs2[0].DoubanID())
}

func (s *reportTestSuite) TearDownSuite() {
	db.DB.MustExec("delete from clippings where data_id = $1", s.c1.DataID)
	db.Clean()
}

func TestreportTestSuite(t *testing.T) {
	suite.Run(t, new(reportTestSuite))
}
