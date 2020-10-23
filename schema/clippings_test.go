package schema

import (
	"context"
	"math/rand"
	"testing"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/issue9/assert"
	"github.com/stretchr/testify/suite"
)

type clippingsTestSuite struct {
	suite.Suite
	c createClippingsArgs
}

func (suite *clippingsTestSuite) SetupSuite() {
	db.InitRedis()
	db.Redis.FlushAll()
	go worker.InitWorker()
	db.InitDB()

	suite.c = createClippingsArgs{
		Payload: []struct {
			Title     string
			Content   string
			BookID    string
			PageAt    string
			CreatedAt string
		}{
			{
				Title:     randString(7),
				Content:   randString(8),
				BookID:    randString(9),
				PageAt:    randString(5),
				CreatedAt: time.Now().Format(time.RFC3339),
			},
		},
	}

	db.DB.MustExec("delete from clippings where content = $1", suite.c.Payload[0].Content)
}

func (suite *clippingsTestSuite) TestSignup() {
	q := &QueryResolver{}

	uid := rand.Intn(1 << 10)

	r, err := q.CreateClippings(
		context.WithValue(context.Background(), "userId", uid),
		suite.c,
	)
	assert.Nil(suite.T(), err)

	assert.Equal(suite.T(), suite.c.Payload[0].Title, r[0].Title())
	assert.Equal(suite.T(), suite.c.Payload[0].Content, r[0].Content())

	_, err = q.CreateClippings(
		context.WithValue(context.Background(), "userId", uid),
		suite.c,
	)
	assert.NotNil(suite.T(), err)
}

func (s *clippingsTestSuite) TearDownSuite() {
	db.Clean()
}

func TestClippingsTestSuite(t *testing.T) {
	suite.Run(t, new(clippingsTestSuite))
}
