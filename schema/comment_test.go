package schema

import (
	"context"
	"math/rand"
	"testing"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/mocks"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type commentsTestSuite struct {
	suite.Suite
	c1 model.Clipping
}

func (suite *commentsTestSuite) SetupSuite() {
	db.InitRedis()
	db.Redis.FlushAll(context.Background())
	go worker.InitWorker()
	db.InitDB()
	model.InitDB()
	ws := &mocks.WechatService{}

	ws.On("MsgCheck", mock.Anything).Return(true, nil)
	wechatService = ws
	commentService = model.NewCommentService()

	c1 := model.Clipping{
		Title:     randString(11),
		Content:   randString(91),
		BookID:    "1",
		PageAt:    "#111",
		DataID:    randString(11),
		Visible:   true,
		CreatedBy: 1,
		Sequence:  1,
	}
	db.DB.MustExec("delete from clippings where data_id = $1", suite.c1.DataID)

	c1.Create()
	suite.c1 = c1
}

func (suite *commentsTestSuite) TestComments() {
	q := &QueryResolver{}

	uid := rand.Intn(1 << 10)

	content := randString(1111)

	comment, err := q.CreateComment(
		context.WithValue(context.Background(), "userId", uid),
		createCommentArgs{
			Cid:     int32(suite.c1.ID),
			Content: content,
		},
	)

	assert.Nil(suite.T(), err)
	assert.Equal(suite.T(), content, comment.Content())

	bls, err := comment.BelongsTo()
	assert.Nil(suite.T(), err)

	assert.Equal(suite.T(), int32(suite.c1.ID), bls.ID())

	clipping, err := q.Clipping(
		context.WithValue(context.Background(), "userId", uid),
		clippingArgs{
			ID: int32(suite.c1.ID),
			Pagination: &pagination{
				Limit:  int32(10),
				LastID: nil,
			},
		},
	)
	assert.Nil(suite.T(), err)
	cs, err := clipping.Comments()
	assert.Nil(suite.T(), err)
	assert.Equal(suite.T(), 1, len(cs))
	assert.Equal(suite.T(), content, cs[0].Content())

	b, _ := cs[0].BelongsTo()
	assert.Equal(suite.T(), int32(suite.c1.ID), b.ID())
}

func (s *commentsTestSuite) TearDownSuite() {
	db.DB.MustExec("delete from clippings where data_id = $1", s.c1.DataID)
	db.Clean()
}

func TestCommentsTestSuite(t *testing.T) {
	suite.Run(t, new(commentsTestSuite))
}
