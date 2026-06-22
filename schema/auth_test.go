package schema

import (
	"context"
	"testing"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/mocks"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/go-redis/cache/v9"
	"github.com/issue9/assert"
	"github.com/stretchr/testify/suite"
)

type authTestSuite struct {
	suite.Suite
	phone   string
	payload signupPayload
}

func (s *authTestSuite) SetupSuite() {
	config.Init()
	db.InitRedis()
	model.InitDB()
	db.Redis.FlushAll(context.Background())

	as := mocks.NewAppleService(s.T())
	go worker.InitWorker(as)
	db.InitDB()
	InitService("")

	email := randString(8)
	otp := model.GenerateRandomDigit(6)

	db.Cache.Set(&cache.Item{
		Ctx:   context.Background(),
		Key:   model.GenerateOTPKey(email),
		Value: otp,
		TTL:   time.Minute * 3,
	})

	s.payload = signupPayload{
		struct {
			Email    string
			Password string
			Otp      string
		}{
			Email:    email,
			Password: randString(7),
			Otp:      otp,
		},
	}
	db.DB.MustExec("delete from users where email = $1", s.payload.Payload.Email)
	db.DB.MustExec("delete from users where email LIKE $1", "phone.%@annatarhe.com")
	s.phone = "+8613700000000"
}

func (suite *authTestSuite) TestSignup() {
	q := &QueryResolver{}
	payload := suite.payload

	authResponse, err := q.Signup(
		context.Background(),
		payload,
	)
	assert.Nil(suite.T(), err)
	assert.Equal(suite.T(), payload.Payload.Email, authResponse.User().Email())

	// Find code in redis

	// ks, _ := db.Redis.Keys(getUserIDBy("*")).Result()
	// assert.Equal(suite.T(), 1, len(ks))
	// r := regexp.MustCompile(`auth:signup:mail:(.*)`)
	// result := r.FindStringSubmatch(ks[0])
	// code := result[1]

	ctx := context.WithValue(context.Background(), model.GinGraphQLContextKey, model.GinGraphQLContextType{
		IP:     "",
		UserID: 1,
	})

	_, err = q.Auth(ctx, authArgs{
		Email: payload.Payload.Email,
		Pwd:   payload.Payload.Password,
	})
	assert.NotNil(suite.T(), err)
}

func (s *authTestSuite) TestAuthByPhone() {
	mockedLC := &mocks.LeancloudService{}
	code := randString(6)

	mockedLC.On("VerifySmsCode", s.phone, code).Return(nil)
	lcServcie = mockedLC

	q := QueryResolver{}

	ctx := context.Background()

	res, err := q.AuthByPhone(ctx, authByPhoneArgs{
		Phone: s.phone,
		Code:  code,
	})

	assert.Nil(s.T(), err)
	assert.Equal(s.T(), "phone.86137*****000@annatarhe.com", res.User().Email())
	assert.Equal(s.T(), "86137*****000", res.User().Phone())
	assert.True(s.T(), res.User().Checked())

	res2, err2 := q.AuthByPhone(ctx, authByPhoneArgs{
		Phone: s.phone,
		Code:  code,
	})
	assert.Nil(s.T(), err2)
	assert.Equal(s.T(), "phone.86137*****000@annatarhe.com", res2.User().Email())
	assert.Equal(s.T(), "86137*****000", res2.User().Phone())
	assert.True(s.T(), res2.User().Checked())
}

func (s *authTestSuite) TearDownSuite() {
	db.Clean()
}

func TestAuthTestSuite(t *testing.T) {
	suite.Run(t, new(authTestSuite))
}
