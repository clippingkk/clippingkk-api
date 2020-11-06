package schema

import (
	"context"
	"testing"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/issue9/assert"
	"github.com/stretchr/testify/suite"
)

type authTestSuite struct {
	suite.Suite
	payload signupPayload
}

func (suite *authTestSuite) SetupSuite() {
	db.InitRedis()
	db.Redis.FlushAll(context.Background())
	go worker.InitWorker()
	db.InitDB()
	InitService()
	suite.payload = signupPayload{
		struct {
			Email       string
			Password    string
			Name        string
			AvatarUrl   string
			FingerPrint string
		}{
			Email:       randString(8),
			Password:    randString(7),
			Name:        randString(9),
			AvatarUrl:   randString(11),
			FingerPrint: randString(16),
		},
	}
	db.DB.MustExec("delete from users where email = $1", suite.payload.Payload.Email)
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

	_, err = q.Auth(context.Background(), authArgs{
		Email: payload.Payload.Email,
		Pwd:   payload.Payload.Password,
	})
	assert.NotNil(suite.T(), err)
}

func (s *authTestSuite) TearDownSuite() {
	db.Clean()
}

func TestAuthTestSuite(t *testing.T) {
	suite.Run(t, new(authTestSuite))
}
