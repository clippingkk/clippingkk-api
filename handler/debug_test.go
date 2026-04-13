package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/ent/user"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/gin-gonic/gin"
	"github.com/issue9/assert"
)

func initDebugHandlerTestDB(t *testing.T) {
	t.Helper()

	setRequiredRuntimeEnv(t)
	config.Init()

	defer func() {
		if recovered := recover(); recovered != nil {
			t.Skipf("skipping DB-dependent debug handler test: %v", recovered)
		}
	}()

	model.InitDB()
	t.Cleanup(func() {
		model.Clean()
	})
}

func setDebugEnv(t *testing.T, value string) {
	t.Helper()

	oldValue, hadValue := os.LookupEnv("CLIPPINGKK_DEBUG")
	if err := os.Setenv("CLIPPINGKK_DEBUG", value); err != nil {
		t.Fatalf("set debug env: %v", err)
	}

	t.Cleanup(func() {
		var err error
		if hadValue {
			err = os.Setenv("CLIPPINGKK_DEBUG", oldValue)
		} else {
			err = os.Unsetenv("CLIPPINGKK_DEBUG")
		}
		if err != nil {
			t.Fatalf("restore debug env: %v", err)
		}
	})
}

func setRequiredRuntimeEnv(t *testing.T) {
	t.Helper()

	requiredEnv := map[string]string{
		"CLIPPINGKK_CF_TURNSTILE_SECRET": "test-turnstile-secret",
		"CLIPPINGKK_STRIPE_SECRET":       "test-stripe-secret",
		"CLIPPINGKK_OPENAI_KEY":          "test-openai-key",
		"CLIPPINGKK_WENQU_TOKEN":         "test-wenqu-token",
		"CLIPPINGKK_S3_BUCKET":           "test-bucket",
		"CLIPPINGKK_S3_HOST":             "https://example.com",
		"CLIPPINGKK_S3_ACCESS_KEY":       "test-access-key",
		"CLIPPINGKK_S3_SECRET_KEY":       "test-secret-key",
	}

	for key, value := range requiredEnv {
		oldValue, hadValue := os.LookupEnv(key)
		if err := os.Setenv(key, value); err != nil {
			t.Fatalf("set required env %s: %v", key, err)
		}

		t.Cleanup(func() {
			var err error
			if hadValue {
				err = os.Setenv(key, oldValue)
			} else {
				err = os.Unsetenv(key)
			}
			if err != nil {
				t.Fatalf("restore required env %s: %v", key, err)
			}
		})
	}
}

func TestDebugTokenRouteDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setDebugEnv(t, "false")
	setRequiredRuntimeEnv(t)
	config.Init()

	engine := SetupGinRoutes()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/debug/token?id=1", nil)
	recorder := httptest.NewRecorder()

	engine.ServeHTTP(recorder, req)

	assert.Equal(t, http.StatusNotFound, recorder.Code)
}

func TestDebugTokenHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setDebugEnv(t, "true")
	initDebugHandlerTestDB(t)

	userEmail := "debug-token-test@annatarhe.com"
	_, _ = model.EntClient.User.Delete().Where(user.Email(userEmail)).Exec(context.Background())
	user, err := model.EntClient.User.
		Create().
		SetName("Debug User").
		SetEmail(userEmail).
		SetPwd("secret").
		SetChecked(true).
		Save(context.Background())
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	engine := SetupGinRoutes()

	t.Run("success", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/debug/token?id="+strconv.Itoa(user.ID), nil)
		recorder := httptest.NewRecorder()

		engine.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)

		var body struct {
			Status int    `json:"status"`
			Msg    string `json:"msg"`
			Data   struct {
				Token string `json:"token"`
			} `json:"data"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode response: %v", err)
		}

		assert.Equal(t, http.StatusOK, body.Status)
		assert.Equal(t, "", body.Msg)
		assert.NotEqual(t, "", body.Data.Token)

		content, err := utils.TokenParser(body.Data.Token)
		if err != nil {
			t.Fatalf("parse token: %v", err)
		}
		assert.Equal(t, user.ID, content.ID)
	})

	t.Run("missing id", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/debug/token", nil)
		recorder := httptest.NewRecorder()

		engine.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("user not found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/debug/token?id=999999", nil)
		recorder := httptest.NewRecorder()

		engine.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusNotFound, recorder.Code)
	})
}
