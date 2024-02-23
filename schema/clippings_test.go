package schema

import (
	"context"
	"math/rand"
	"testing"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/mocks"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type clippingsTestSuite struct {
	suite.Suite
	c1Content string
	c2Content string
	c3Content string
}

func (s *clippingsTestSuite) SetupSuite() {
	config.Init()
	db.InitRedis()
	db.Redis.FlushAll(context.Background())
	as := mocks.NewAppleService(s.T())
	go worker.InitWorker(as)
	db.InitDB()
	model.InitDB()
	InitService("")

	s.c1Content = randString(92)
	s.c2Content = randString(90)
	s.c3Content = randString(91)
}

func (s *clippingsTestSuite) TestCreateClipping() {
	q := &QueryResolver{}

	uid := rand.Intn(1 << 7)

	c := clippingInput{
		Title:     randString(7),
		Content:   s.c1Content,
		BookID:    randString(9),
		PageAt:    randString(5),
		CreatedAt: time.Now().Format(time.RFC3339),
	}

	title2 := randString(8)

	c2 := clippingInput{
		Title:     title2,
		Content:   s.c3Content,
		BookID:    randString(10),
		PageAt:    randString(6),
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

	assert.Nil(s.T(), err)
	assert.Len(s.T(), rbs, 0)

	r, err := q.CreateClippings(
		ctx,
		createClippingsArgs{
			Payload: []clippingInput{c},
			Visible: &visible,
		},
	)
	assert.Nil(s.T(), err)

	assert.Equal(s.T(), c.Title, r[0].Title())
	assert.Equal(s.T(), c.Content, r[0].Content())
	assert.True(s.T(), r[0].Visible())
	// 默认 kindle
	assert.Equal(s.T(), "kindle", r[0].Source())

	cs2, err := q.CreateClippings(
		ctx,
		createClippingsArgs{
			Payload: []clippingInput{c, c2},
			Visible: &visible,
		},
	)
	assert.Nil(s.T(), err)
	assert.Len(s.T(), cs2, 2)

	assert.EqualValues(s.T(), title2, cs2[1].Title())
	assert.EqualValues(s.T(), s.c3Content, cs2[1].Content())

	cid := r[0].ID()

	cc, err := q.ToggleClippingVisible(
		ctx,
		toggleClippingVisibleArgs{
			IDs: []int32{cid},
		},
	)
	assert.Nil(s.T(), err)
	assert.False(s.T(), cc[0].Visible())

	rbs2, err := q.Books(ctx, booksArgs{
		Pagination: paginationLegacy{
			Limit:  10,
			Offset: 0,
		},
	})
	assert.Nil(s.T(), err)
	assert.Len(s.T(), rbs2, 2)

	// edit
	nc2, err := q.EditClipping(ctx, editClippingArgs{
		ID:      cid,
		Content: s.c2Content,
	})
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), s.c2Content, nc2.Content())

	// delete
	_, err = q.DeleteClipping(ctx, deleteClippingArgs{
		ID: cid,
	})
	assert.Nil(s.T(), err)

	rbs3, err := q.Books(ctx, booksArgs{
		Pagination: paginationLegacy{
			Limit:  10,
			Offset: 0,
		},
	})
	assert.Nil(s.T(), err)
	assert.Len(s.T(), rbs3, 2)

	rc3, err := rbs3[0].ClippingsCount(ctx)
	assert.Nil(s.T(), err)
	assert.EqualValues(s.T(), 1, rc3)

	rc3l, err := rbs3[0].Clippings(ctx)
	assert.Nil(s.T(), err)
	assert.Len(s.T(), rc3l, 1)
}

func (s *clippingsTestSuite) TearDownSuite() {
	db.DB.MustExec("delete from clippings where content = $1 OR content = $2 OR content = $3", s.c1Content, s.c2Content, s.c3Content)
	db.Redis.Close()
	db.Clean()
}

func TestClippingsTestSuite(t *testing.T) {
	suite.Run(t, new(clippingsTestSuite))
}
