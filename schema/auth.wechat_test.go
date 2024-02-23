package schema

import (
	"context"
	"fmt"
	"testing"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/mocks"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/issue9/assert"
	"github.com/stretchr/testify/suite"
)

type authWechatTestSuite struct {
	suite.Suite
	mpCode     string
	normalUser *model.User
	openid     string
}

func (s *authWechatTestSuite) SetupSuite() {
	config.Init()
	db.InitRedis()
	model.InitDB()
	db.Redis.FlushAll(context.Background())

	as := mocks.NewAppleService(s.T())
	go worker.InitWorker(as)
	db.InitDB()
	InitService("")

	ws := &mocks.WechatService{}

	mpCode := randString(8)
	openid := randString(1 << 4)
	s.openid = openid

	ws.On("Login", mpCode).Return(db.WechatLoginResponse{
		OpenID:     openid,
		SessionKey: randString(1 << 6),
		UnionID:    "",
		ErrCode:    0,
		ErrMsg:     "",
	}, nil)
	s.mpCode = mpCode
	wechatService = ws

	normalUser := &model.User{
		Name:    randString(1 << 2),
		Email:   randString(1 << 3),
		Pwd:     randString(1 << 4),
		Avatar:  randString(1 << 5),
		Checked: true,
	}

	normalUser.Create()
	s.normalUser = normalUser
}

func (suite *authWechatTestSuite) TestMpLoginAndBind() {
	q := &QueryResolver{}

	authResponse, err := q.MpAuth(
		context.Background(),
		mpAuthArgs{
			Code: suite.mpCode,
		},
	)
	assert.Nil(suite.T(), err)

	uid := authResponse.User().ID()

	assert.NotEqual(suite.T(), suite.normalUser.ID, int(uid))

	// 获取正常用户的 bind key
	key, err := q.WechatBindKey(context.WithValue(context.Background(), "userId", suite.normalUser.ID))
	assert.Nil(suite.T(), err)

	// 小程序用户绑定正常用户
	res, err := q.WechatBindByKey(
		context.WithValue(context.Background(), "userId", int(uid)),
		wechatBindByKeyArgs{
			Key: key,
		},
	)
	assert.Nil(suite.T(), err)
	assert.Equal(suite.T(), suite.normalUser.ID, int(res.User().ID()))
}

func (s *authWechatTestSuite) TearDownSuite() {
	db.DB.MustExec(
		"delete from users where email = $1 OR email = $2",
		s.normalUser.Email,
		fmt.Sprintf("wechat.mp.%s@clippingkk.annatarhe.com", s.openid),
	)
	db.DB.MustExec(
		"delete from external_accounts where wechat_openid = $1",
		s.openid,
	)

	db.Clean()
}

func TestAuthWechatTestSuite(t *testing.T) {
	suite.Run(t, new(authWechatTestSuite))
}
