package schema

import (
	"context"
	"testing"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/mocks"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type reactionsTestSuite struct {
	suite.Suite
	u *model.User
	c *model.Clipping
}

func (s *reactionsTestSuite) SetupSuite() {
	db.InitRedis()
	db.Redis.FlushAll(context.Background())
	as := mocks.NewAppleService(s.T())
	go worker.InitWorker(as)
	db.InitDB()
	model.InitDB()
	InitService("")

	user := &model.User{
		Name:    randString(1 << 2),
		Email:   randString(1<<3) + ".testing@annatarhe.com",
		Pwd:     randString(1 << 4),
		Avatar:  randString(1 << 5),
		Checked: true,
	}
	s.u = user
	db.DB.MustExec("delete from users where email = $1", s.u.Email)
	user.Create()

	clipping := &model.Clipping{
		Title:     randString(1 << 3),
		Content:   randString(1 << 4),
		BookID:    "11",
		PageAt:    randString(1 << 2),
		CreatedBy: user.ID,
		Visible:   true,
		Source:    1,
		CreatedAt: time.Now(),
	}

	s.c = clipping

	db.DB.MustExec("delete from reactions where creator = $1", s.u.ID)
	db.DB.MustExec("delete from clippings where content = $1", clipping.Content)

	if err := clippingService.Create(context.Background(), clipping); err != nil {
		logrus.Panicln(err)
	}
}

func (suite *reactionsTestSuite) TestReactions() {
	q := &QueryResolver{}

	sym := "🙃"

	ctx := context.Background()

	withUserCtx := context.WithValue(ctx, "userId", suite.u.ID)
	result, err := q.CreateReaction(
		withUserCtx,
		createReactionArgs{
			Target:   "clipping",
			TargetID: int32(suite.c.ID),
			Symbol:   sym,
		},
	)

	assert.Nil(suite.T(), err)
	assert.True(suite.T(), result)

	res, err := q.Clipping(
		withUserCtx,
		clippingArgs{
			ID:         int32(suite.c.ID),
			Pagination: nil,
		},
	)
	assert.Nil(suite.T(), err)
	actions, err := res.Reactions(ctx)
	assert.Nil(suite.T(), err)
	assert.Len(suite.T(), actions, 1)
	creator, err := actions[0].Creator(
		withUserCtx,
	)
	assert.Nil(suite.T(), err)
	assert.Equal(suite.T(), sym, actions[0].Symbol())
	assert.Equal(suite.T(), "clipping", actions[0].Target())
	assert.Equal(suite.T(), suite.u.Name, creator.Name())
	assert.Equal(suite.T(), suite.u.Avatar, creator.Avatar())
	// 默认 kindle

	cc, err := q.Clipping(withUserCtx, clippingArgs{
		ID: int32(suite.c.ID),
	})
	assert.Nil(suite.T(), err)
	rcData := cc.ReactionData()
	rcCount, err := rcData.Count(withUserCtx)
	assert.Nil(suite.T(), err)
	assert.EqualValues(suite.T(), 1, rcCount)
	rcSymCounts, err := rcData.SymbolCounts(withUserCtx)
	assert.Nil(suite.T(), err)
	assert.Len(suite.T(), rcSymCounts, 1)
	theSymbol := rcSymCounts[0]
	rcSymbol := theSymbol.Symbol()
	assert.Equal(suite.T(), sym, rcSymbol)
	rcSymCnt, err := theSymbol.Count(withUserCtx)
	assert.Nil(suite.T(), err)
	assert.EqualValues(suite.T(), 1, rcSymCnt)
	hasDone, err := theSymbol.Done(withUserCtx)
	assert.Nil(suite.T(), err)
	assert.True(suite.T(), hasDone)
	recents, err := theSymbol.Recently(withUserCtx)
	assert.Nil(suite.T(), err)
	assert.Len(suite.T(), recents, 1)
	firstRecent := recents[0]
	assert.EqualValues(suite.T(), actions[0].ID(), firstRecent.ID())

	result2, err := q.RemoveReaction(
		withUserCtx,
		removeReactionArgs{
			Rid: actions[0].ID(),
		},
	)
	assert.Nil(suite.T(), err)
	assert.True(suite.T(), result2)

	res2, _ := q.Clipping(
		withUserCtx,
		clippingArgs{
			ID:         int32(suite.c.ID),
			Pagination: nil,
		},
	)
	a2, _ := res2.Reactions(ctx)
	assert.Len(suite.T(), a2, 0)
}

func (s *reactionsTestSuite) TearDownSuite() {
	db.DB.MustExec("delete from reactions where creator = $1", s.u.ID)
	db.DB.MustExec("delete from clippings where content = $1", s.c.Content)
	db.DB.MustExec("delete from users where email = $1", s.u.Email)
	db.Clean()
}

func TestReactionsTestSuite(t *testing.T) {
	suite.Run(t, new(reactionsTestSuite))
}
