package schema

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/mocks"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/go-redis/cache/v9"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type authAppleTestSuite struct {
	suite.Suite
	phone       string
	appleUnique string
	payload     signupPayload
}

func (s *authAppleTestSuite) SetupSuite() {
	godotenv.Load("../.env.testing")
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

	s.appleUnique = randString(1 << 3)
	db.DB.MustExec("delete from external_accounts where apple_unique = $1", s.appleUnique)
	db.DB.MustExec("delete from users where email = $1", s.payload.Payload.Email)
	db.DB.MustExec("delete from users where email LIKE $1", "phone.%@annatarhe.com")
	s.phone = "+86137000" + randString(5)
}

func (s *authAppleTestSuite) TestLoginByAppleAndBind() {
	verifyPayload := appleVerifyPayloadArgs{
		Code:     randString(1 << 2),
		IdToken:  randString(1 << 3),
		State:    randString(2),
		Platform: "web",
	}
	phoneVerifyCode := "123456"

	q := &QueryResolver{}
	as := mocks.NewAppleService(s.T())
	lcs := mocks.NewLeancloudService(s.T())
	appleService = as
	lcServcie = lcs
	mockedAAResp := model.AppleAuthResponse{
		Unique:         s.appleUnique,
		Email:          randString(7),
		EmailVerified:  true,
		IsPrivateEmail: true,
	}

	as.On("DoWebAuth", mock.Anything, verifyPayload.Code, mock.AnythingOfType("string")).Return(mockedAAResp, nil)
	as.On("GetUserInfo", mock.Anything, mock.AnythingOfType("string")).Return(mockedAAResp, nil)
	lcs.On("VerifySmsCode", s.phone, phoneVerifyCode).Return(nil)

	ctx := context.WithValue(context.Background(), model.GinGraphQLContextKey, model.GinGraphQLContextType{
		IP:     "",
		UserID: 1,
	})

	resp, err := q.LoginByApple(ctx, appleAuthArgs{
		Payload: verifyPayload,
	})

	assert.Nil(s.T(), err)
	assert.True(s.T(), resp.isFrom3rdPart)

	_, err = q.BindAppleUnique(ctx, bindAppleUniqueArgs{
		Phone:   &s.phone,
		Code:    &phoneVerifyCode,
		Payload: verifyPayload,
	})
	assert.Error(s.T(), err)

	// create a user, and bind should be ok
	maskedPhone := utils.MaskPhone(s.phone, 5, 3)

	uu := model.
		EntClient.
		User.
		Create().
		SetPhone(strings.TrimPrefix(s.phone, "+")).
		SetEmail(fmt.Sprintf("phone.%s@annatarhe.com", maskedPhone)).
		SetName("user." + s.phone).
		SetPwd("phone_user").
		SetChecked(true).
		SaveX(ctx)
	ctx = context.WithValue(context.Background(), model.GinGraphQLContextKey, model.GinGraphQLContextType{
		IP:     "",
		UserID: uu.ID,
	})
	ctx = context.WithValue(ctx, "userId", uu.ID)

	bindResp, err := q.BindAppleUnique(ctx, bindAppleUniqueArgs{
		Phone:   &s.phone,
		Code:    &phoneVerifyCode,
		Payload: verifyPayload,
	})

	assert.Nil(s.T(), err)
	assert.NotEmpty(s.T(), bindResp.Token())

	dt := randString(11)

	ut, err := q.BindDeviceToken(ctx, bindDeviceTokenArgs{
		Os:             "ios",
		DeviceId:       "aaaaa",
		DeviceName:     "bbbbb",
		AppVersion:     "1.1.1",
		OsVersion:      "2.2.2",
		IosDeviceToken: dt,
	})
	assert.Nil(s.T(), err)

	assert.EqualValues(s.T(), uu.ID, ut.ID())

	myId := int32(uu.ID)
	meRes, err := q.Me(ctx, meArgs{
		ID: &myId,
	})
	assert.Nil(s.T(), err)
	exts, err := meRes.ExternalInfo(ctx)
	assert.Nil(s.T(), err)
	logrus.Println("app unique", meRes.ID(), exts.AppleUnique())
	assert.EqualValues(s.T(), mockedAAResp.Unique, exts.AppleUnique())

	dis, err := meRes.Devices(ctx)
	assert.Nil(s.T(), err)
	assert.Len(s.T(), dis, 1)
	di := dis[0]
	assert.EqualValues(s.T(), dt, di.IosDeviceToken())
}

func (s *authAppleTestSuite) TearDownSuite() {
	db.DB.MustExec("delete from external_accounts where apple_unique = $1", s.appleUnique)
	db.DB.MustExec("delete from users where email = $1", s.payload.Payload.Email)
	db.DB.MustExec("delete from users where email LIKE $1", "phone.%@annatarhe.com")
	model.Clean()
	db.Clean()
}

func TestAuthAppleTestSuite(t *testing.T) {
	suite.Run(t, new(authAppleTestSuite))
}
