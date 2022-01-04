package schema

import (
	"context"
	"math/rand"
	"testing"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/issue9/assert"
	"github.com/stretchr/testify/suite"
)

type clippingsTestSuite struct {
	suite.Suite
	c1Content string
	c2Content string
}

func (suite *clippingsTestSuite) SetupSuite() {
	db.InitRedis()
	db.Redis.FlushAll(context.Background())
	go worker.InitWorker()
	db.InitDB()
	model.InitDB()
	InitService("")

	suite.c1Content = randString(92)
	suite.c2Content = randString(90)

	db.DB.MustExec("delete from clippings where content = $1 OR content = $2", suite.c1Content, suite.c2Content)
}

func (suite *clippingsTestSuite) TestCreateClipping() {
	q := &QueryResolver{}

	uid := rand.Intn(1 << 10)

	c := clippingInput{
		Title:     randString(7),
		Content:   suite.c1Content,
		BookID:    randString(9),
		PageAt:    randString(5),
		CreatedAt: time.Now().Format(time.RFC3339),
	}

	ctx := context.WithValue(context.Background(), "userId", uid)

	visible := true

	rbs, err := q.Books(ctx, booksArgs{
		Pagination: paginationLegacy{
			Limit:  10,
			Offset: 0,
		},
	})
	assert.Nil(suite.T(), err)
	assert.Length(suite.T(), rbs, 0)

	r, err := q.CreateClippings(
		ctx,
		createClippingsArgs{
			Payload: []clippingInput{c},
			Visible: &visible,
		},
	)
	assert.Nil(suite.T(), err)

	assert.Equal(suite.T(), c.Title, r[0].Title())
	assert.Equal(suite.T(), c.Content, r[0].Content())
	assert.True(suite.T(), r[0].Visible())
	// 默认 kindle
	assert.Equal(suite.T(), "kindle", r[0].Source())

	_, err = q.CreateClippings(
		ctx,
		createClippingsArgs{
			Payload: []clippingInput{c},
			Visible: &visible,
		},
	)
	assert.Nil(suite.T(), err)

	cc, err := q.ToggleClippingVisible(
		ctx,
		toggleClippingVisibleArgs{
			IDs: []int32{r[0].ID()},
		},
	)
	assert.Nil(suite.T(), err)
	assert.False(suite.T(), cc[0].Visible())

	rbs2, err := q.Books(ctx, booksArgs{
		Pagination: paginationLegacy{
			Limit:  10,
			Offset: 0,
		},
	})
	assert.Nil(suite.T(), err)
	assert.Length(suite.T(), rbs2, 1)
}

func (s *clippingsTestSuite) TearDownSuite() {
	db.Clean()
}

func TestClippingsTestSuite(t *testing.T) {
	suite.Run(t, new(clippingsTestSuite))
}
