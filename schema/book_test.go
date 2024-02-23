package schema

import (
	"context"
	"fmt"
	"math/rand"
	"sort"
	"testing"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/clipping"
	"github.com/clippingkk/clippingkk-api/mocks"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type bookTestSuite struct {
	suite.Suite
	bookID string
	uid    int
	cs     []*ent.Clipping
}

func (s *bookTestSuite) SetupSuite() {
	config.Init()
	ctx := context.Background()
	db.InitRedis()
	model.InitDB()
	db.Redis.FlushAll(context.Background())
	as := mocks.NewAppleService(s.T())
	go worker.InitWorker(as)
	db.InitDB()
	InitService("")

	s.uid = rand.Intn(1 << 8)
	s.bookID = randString(1 << 6)

	var cs []*ent.ClippingCreate

	for i := 0; i < rand.Intn(1<<5)+1; i++ {
		content := randString(1 << 6)
		pageAt := randString(1 << 4)

		dataID := utils.Sha256Encode(fmt.Sprintf("%s%s%d", content, pageAt, s.uid))
		cs = append(
			cs,
			model.
				EntClient.
				Clipping.
				Create().
				SetTitle(randString(1<<5)).
				SetContent(content).
				SetBookId(s.bookID).
				SetPageAt(pageAt).
				SetDataId(dataID).
				SetCreatedBy(s.uid).
				SetSeq(-1).
				SetCreatedAt(time.Now().Add(-time.Hour*24*time.Duration(i))),
		)
	}

	cs2, err := model.
		EntClient.
		Clipping.
		CreateBulk(cs...).
		Save(ctx)

	if err != nil {
		logrus.Panicln(err)
	}

	s.cs = cs2
}

func (s *bookTestSuite) TestBookResolver() {
	q := &QueryResolver{}

	uid := int32(s.uid)

	ctx := context.WithValue(context.Background(), "userId", s.uid)

	bs, err := q.Books(ctx, booksArgs{
		UID: &uid,
		Pagination: paginationLegacy{
			Limit:  10,
			Offset: 0,
		},
	})

	assert.Nil(s.T(), err)
	assert.Len(s.T(), bs, 1)

	b := bs[0]
	assert.Equal(s.T(), s.bookID, b.doubanID)

	logrus.Println(s.cs)
	// desc
	sort.SliceStable(s.cs, func(i, j int) bool {
		return s.cs[i].CreatedAt.After(s.cs[j].CreatedAt)
	})

	firstReadingAtStr, err := b.StartReadingAt(context.Background())
	assert.Nil(s.T(), err)
	startReadingAt, err := time.Parse(time.RFC3339, firstReadingAtStr)
	assert.Nil(s.T(), err)

	assert.True(s.T(), startReadingAt.UTC().Format(time.RFC3339) == s.cs[len(s.cs)-1].CreatedAt.UTC().Format(time.RFC3339))

	lastReadingAtStr, err := b.LastReadingAt(context.Background())
	assert.Nil(s.T(), err)
	lastReadingAt, err := time.Parse(time.RFC3339, lastReadingAtStr)
	assert.Nil(s.T(), err)

	assert.True(s.T(), lastReadingAt.UTC().Format(time.RFC3339) == s.cs[0].CreatedAt.UTC().Format(time.RFC3339))

	isLastReading, err := b.IsLastReadingBook(ctx)
	assert.Nil(s.T(), err)
	assert.True(s.T(), isLastReading)
}

func (s *bookTestSuite) TearDownSuite() {
	model.EntClient.Clipping.Delete().Where(clipping.CreatedBy(s.uid)).ExecX(context.Background())
	db.Clean()
}

func TestBookTestSuite(t *testing.T) {
	suite.Run(t, new(bookTestSuite))
}
