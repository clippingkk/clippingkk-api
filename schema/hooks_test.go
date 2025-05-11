package schema

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/ent/user"
	"github.com/clippingkk/clippingkk-api/mocks"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/go-redis/cache/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type hooksTestSuite struct {
	suite.Suite
	ms      model.MailService
	payload signupPayload
}

func (s *hooksTestSuite) SetupSuite() {
	config.Init()
	db.InitRedis()
	db.Redis.FlushAll(context.Background())
	ms := mocks.NewMailService(s.T())

	as := mocks.NewAppleService(s.T())
	go worker.InitWorker(as)
	db.InitDB()
	model.InitDB()

	email := randString(5)
	otp := model.GenerateRandomDigit(3)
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
	db.Cache.Set(&cache.Item{
		Ctx:   context.Background(),
		Key:   model.GenerateOTPKey(email),
		Value: otp,
		TTL:   time.Minute * 3,
	})
	s.ms = mailService
	mailService = ms

	ms.On("Send", email, mock.AnythingOfType("string")).Return(nil)
}

func (s *hooksTestSuite) TestWebHookExecution() {
	q := &QueryResolver{}

	payload := s.payload

	authResponse, err := q.Signup(
		context.Background(),
		payload,
	)
	assert.Nil(s.T(), err)
	assert.Equal(s.T(), payload.Payload.Email, authResponse.User().Email())

	uid := authResponse.User().ID()
	ctx := context.WithValue(context.Background(), "userId", int(uid))

	// upgrade to premium
	err = model.
		EntClient.
		User.
		UpdateOneID(int(uid)).
		SetPremiumEndAt(time.Now().Add(1 * time.Hour)).
		Exec(ctx)
	assert.Nil(s.T(), err)

	calledCount := 0

	handler := func(w http.ResponseWriter, r *http.Request) {
		calledCount++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"ok":true}`)
	}

	server := httptest.NewServer(http.HandlerFunc(handler))
	defer server.Close()

	hookUrl := server.URL

	createdHook, err := q.CreateWebHook(ctx, createWebHookArgs{
		Step:    webHookStepOnCreateClippings,
		HookUrl: hookUrl,
	})
	assert.Nil(s.T(), err)
	assert.EqualValues(s.T(), hookUrl, createdHook.HookUrl())

	assert.Equal(s.T(), 0, calledCount)
	onCreateClippingsHook(ctx, int(uid), []model.Clipping{
		{
			ID:        1,
			Title:     "Bad Blood: Secrets and Lies in a Silicon Valley Startup",
			Content:   "the reader called a photomultiplier",
			BookID:    "30473907",
			PageAt:    "27",
			DataID:    "e75095e2cc9e31463dbba3fe4197d3a5f15b1c78675462353565a14a1f044e57",
			Visible:   true,
			CreatedBy: int(uid),
			CreatedAt: time.Now().Add(-1 * time.Hour),
			UpdatedAt: time.Now(),
			Sequence:  -1,
			Source:    1,
		},
	})
	assert.Equal(s.T(), 1, calledCount)

	wh, err := q.WebHook(ctx, webhookArgs{
		ID: createdHook.ID(),
	})
	assert.Nil(s.T(), err)

	recordsResp, err := wh.Records(ctx)
	assert.Nil(s.T(), err)
	count, err := recordsResp.Count(ctx)
	assert.Nil(s.T(), err)
	assert.EqualValues(s.T(), 1, count)

	records, err := recordsResp.Records(ctx)
	assert.Nil(s.T(), err)
	assert.Len(s.T(), records, 1)

	record := records[0]
	assert.Contains(s.T(), record.RequestUrl(), hookUrl)
	assert.NotEmpty(s.T(), record.RequestHeaders())
	assert.NotEmpty(s.T(), record.RequestBody())
	assert.Equal(s.T(), record.RequestIP(), "")
	assert.EqualValues(s.T(), record.ResponseStatus(), 400)
	assert.NotEmpty(s.T(), record.ResponseHeaders())
	assert.Equal(s.T(), record.ResponseBody(), `{"ok":true}`)
	assert.NotEmpty(s.T(), record.StartTime())
	assert.NotEmpty(s.T(), record.EndTime())
	assert.Equal(s.T(), record.ErrorMessage(), "")

	deletedRes, err := q.DeleteWebHook(ctx, deleteWebHookArgs{ID: createdHook.ID()})
	assert.Nil(s.T(), err)
	assert.True(s.T(), deletedRes)

}

func (s *hooksTestSuite) TearDownSuite() {
	ctx := context.Background()
	model.EntClient.User.Delete().Where(user.Email(s.payload.Payload.Email)).Exec(ctx)
	db.Clean()
	mailService = s.ms
}

func TestHooksTestSuite(t *testing.T) {
	suite.Run(t, new(hooksTestSuite))
}
