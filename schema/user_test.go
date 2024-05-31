package schema

import (
	"context"
	"testing"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/mocks"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type userTestSuite struct {
	suite.Suite
	u *model.User
}

func (s *userTestSuite) SetupSuite() {
	db.InitRedis()
	db.Redis.FlushAll(context.Background())
	as := mocks.NewAppleService(s.T())
	go worker.InitWorker(as)
	db.InitDB()
	model.InitDB()
	InitService("")
	// TODO: fixme
	is := mocks.NewImageService(s.T())
	is.On("DeleteImage", mock.AnythingOfType("context.Context"), mock.AnythingOfType("string")).Return(nil)
	imageService = is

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
}

func (suite *userTestSuite) TestUserInfoUpdate() {
	q := &QueryResolver{}

	avatar := randString(1 << 4)
	bio := randString(1<<8 - 1)

	withUserCtx := context.WithValue(context.Background(), "userId", suite.u.ID)
	result, err := q.UpdateUserProfile(
		withUserCtx,
		updateUserProfileArgs{
			Avatar: &avatar,
			Bio:    &bio,
		},
	)
	assert.Nil(suite.T(), err)
	assert.Equal(suite.T(), suite.u.ID, int(result.ID()))
	assert.Equal(suite.T(), avatar, result.Avatar())
	assert.Equal(suite.T(), bio, result.Bio())

	bio2 := randString(1 << 2)
	result2, err2 := q.UpdateUserProfile(
		withUserCtx,
		updateUserProfileArgs{
			Bio: &bio2,
		},
	)

	assert.Nil(suite.T(), err2)
	assert.Equal(suite.T(), suite.u.ID, int(result.ID()))
	assert.Equal(suite.T(), avatar, result.Avatar())
	assert.Equal(suite.T(), bio2, result2.Bio())
}

func (s *userTestSuite) TearDownSuite() {
	db.DB.MustExec("delete from users where email = $1", s.u.Email)
	db.Clean()
}

func TestUserTestSuite(t *testing.T) {
	suite.Run(t, new(userTestSuite))
}
