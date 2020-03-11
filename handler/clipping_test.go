package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/httptest"
	"github.com/stretchr/testify/suite"
)

type UserClippingTestSuite struct {
	suite.Suite
	app       *iris.Application
	email     string
	pwd       string
	avatarUrl string
	name      string
}

// Make sure that VariableThatShouldStartAtFive is set to five
// before each test
func (suite *UserClippingTestSuite) SetupSuite() {
	suite.app = GetApp()
	go worker.InitWorker()
	db.DB.MustExec("TRUNCATE users RESTART IDENTITY CASCADE;")
	db.DB.MustExec("TRUNCATE clippings RESTART IDENTITY CASCADE;")
	db.Redis.FlushAll()
	suite.email = utils.RandStringRunes(18) + "@annatarhe.com"
	suite.pwd = utils.RandStringRunes(18)
	suite.avatarUrl = utils.RandStringRunes(22)
	suite.name = utils.RandStringRunes(11)
}

func TestClippingTestSuite(t *testing.T) {
	suite.Run(t, new(UserClippingTestSuite))
}

func (suite *UserClippingTestSuite) TearDownSuite() {
	db.DB.Close()
	db.Redis.Close()
}

func (suite *UserClippingTestSuite) TestCreateClippings() {
	e := httptest.New(suite.T(), suite.app)

	clippings := make([]localClippingItem, 0)
	expectedClipping := make([]model.Clipping, 0)
	atime := "2020-02-01T18:12:18.000000000Z"
	d, _ := time.Parse(time.RFC3339, atime)
	for i := 0; i < 10; i++ {
		l := localClippingItem{
			Title:     "论法的精神 (孟德斯鸠)",
			Content:   "很显然，这段对人类尊严的歌颂中所描写的一些“不平凡的，伟大的”事物正是美学家所谓“崇高”的对象，其中有康德所说的“数量的”（大河和海洋）和“力量的”（人的尊严）两种崇高，并且指出“崇高”的特征是伟大和不平凡，“崇高”的效果是提高人的情绪和自尊感。这里面已经有康德的解释崇高的学说的萌芽了。趁便指出，这段话也是古典主义者所崇奉的“人道主义”的最早的一段文献" + strconv.Itoa(i),
			BookID:    "10876715",
			PageAt:    "Location 901-903",
			CreatedAt: atime,
		}
		clippings = append(clippings, l)

		expectedClipping = append(expectedClipping, model.Clipping{
			// ID:        int64(i),
			Title:     l.Title,
			Content:   l.Content,
			BookID:    l.BookID,
			PageAt:    l.PageAt,
			DataID:    "",
			CreatedBy: 1,
			CreatedAt: d,
			// UpdatedAt: time.Now(),
			// Sequence: i,
		})
	}

	t, _ := utils.TokenGenerator(1)

	b, _ := json.Marshal(localClippings{
		Clippings: clippings,
	})

	result403 := e.POST("/api/clippings/multip/create").WithHeader("authorization", "Bearer "+t).WithBytes(b).Expect().Status(200).JSON()
	result403.Equal(output{
		Status: http.StatusOK,
		Msg:    "",
		Data:   expectedClipping,
	})
}
