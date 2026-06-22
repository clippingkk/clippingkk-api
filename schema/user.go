package schema

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/ent/user"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/getsentry/sentry-go"
	"github.com/go-redis/cache/v9"
	"github.com/go-redis/redis_rate/v10"
	"github.com/hibiken/asynq"
	"github.com/sirupsen/logrus"
)

func getUserProfileCacheKey(id int) string {
	return fmt.Sprintf("user:%d:profile:cache", id)
}

type userAnalysis struct {
	user          model.User
	requestUserID int
}

type updateUserProfileArgs struct {
	Name   *string
	Avatar *string
	Bio    *string
	Domain *string
}

func (QueryResolver) UpdateUserProfile(ctx context.Context, args updateUserProfileArgs) (userResponse, error) {
	userid := ctx.Value("userId").(int)

	response := userResponse{
		requestUserID: userid,
	}

	u := &model.User{
		ID: userid,
	}

	if err := u.LoadByID(u.ID); err != nil {
		return response, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	// 域名职能改一次
	if args.Domain != nil && u.Domain != "" {
		return response, NewGraphQLHttpError(http.StatusTooManyRequests, errors.New("domain already changed"))
	}

	hub := sentry.GetHubFromContext(ctx)

	if args.Avatar != nil {
		// TODO: check is NFT avatar

		if err := imageService.DeleteImage(ctx, u.Avatar); err != nil {
			logrus.Errorln(err)
			hub.WithScope(func(scope *sentry.Scope) {
				scope.SetUser(sentry.User{
					Email:    u.Email,
					ID:       strconv.Itoa(u.ID),
					Username: u.Name,
				})
				scope.SetContext("avatar", sentry.Context{"avatar": u.Avatar})
				hub.CaptureException(err)
			})
		}
	}

	// 只有全新手机注册的用户才能改名
	newName := ""
	if args.Name != nil && strings.HasPrefix(u.Name, "user.") {
		if strings.HasPrefix(*args.Name, "user.") {
			return response, NewGraphQLHttpError(http.StatusBadRequest, fmt.Errorf("name: %s is invalid", *args.Name))
		}
		newName = *args.Name
	}

	if args.Domain != nil {
		if err := isDomainValid(*args.Domain); err != nil {
			return response, NewGraphQLHttpError(http.StatusBadRequest, err)
		}
		exist, err := model.EntClient.User.Query().Where(user.Domain(*args.Domain)).Exist(ctx)
		if err != nil {
			return response, NewGraphQLHttpError(http.StatusInternalServerError, err)
		}
		if exist {
			return response, NewGraphQLHttpError(http.StatusConflict, errors.New("domain exist, change another one"))
		}
	}

	err := u.Update(newName, args.Avatar, args.Bio, nil, args.Domain)
	if err != nil {
		return response, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	err = db.Cache.Delete(ctx, getUserProfileCacheKey(u.ID))
	if err != nil {
		logrus.Warnln(err)
		err = nil
	}

	response.user = *u
	return response, nil
}

func (u userResponse) Analysis() userAnalysis {
	return userAnalysis{
		user:          u.user,
		requestUserID: u.requestUserID,
	}
}

type analysisDataItem struct {
	date  string
	count int
}

func (a userAnalysis) Monthly() ([]analysisDataItem, error) {
	result := make([]analysisDataItem, 0)
	resp, err := model.FetchUserClippingsCountMonthly(a.user.ID)

	if err != nil {
		return result, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	for _, v := range resp {
		result = append(result, analysisDataItem{
			date:  v.YearMonth,
			count: v.Count,
		})
	}
	return result, nil
}
func (a userAnalysis) Daily() ([]analysisDataItem, error) {
	result := make([]analysisDataItem, 0)
	resp, err := model.FetchUserClippingsCountDaily(a.user.ID)

	if err != nil {
		return result, NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	for _, v := range resp {
		result = append(result, analysisDataItem{
			date:  v.Date,
			count: v.Count,
		})
	}
	return result, nil
}

func (a analysisDataItem) Date() string {
	return a.date
}
func (a analysisDataItem) Count() int32 {
	return int32(a.count)
}

func (u userResponse) Recent3mReadings(ctx context.Context) ([]string, error) {
	// 3 个月以内的书
	bookIDs, err := u.user.RecentReadings(ctx, -time.Hour*24*30*3)
	return bookIDs, err
}

type sendResetTempCodeArgs struct {
	Email string
}

func getResetTempCodeKey(email string) string {
	return fmt.Sprintf("auth:resetPassword:%s", email)
}
func getResetTempCodeLimitKey(email string) string {
	return fmt.Sprintf("auth:resetTempCode:%s:limit", email)
}

func (QueryResolver) SendResetTempCode(ctx context.Context, args sendResetTempCodeArgs) (bool, error) {
	res, err := db.Limiter.Allow(ctx, getResetTempCodeLimitKey(args.Email), redis_rate.PerMinute(1))

	if err != nil {
		return false, err
	}

	if res.Remaining <= 0 {
		return false, NewGraphQLHttpError(http.StatusTooManyRequests, errors.New("too many request"))
	}

	code := randString(6)

	if err := db.Cache.Set(&cache.Item{
		Ctx:   ctx,
		Key:   getResetTempCodeKey(args.Email),
		Value: code,
		TTL:   time.Duration(time.Minute * 10),
	}); err != nil {
		return false, err
	}
	// send email here

	if err := mailService.SendPlainTextMessage(args.Email, "重置密码验证码", "您的重置密码验证码是（有效期十分钟）： "+code); err != nil {
		return false, err
	}

	return true, nil
}

type resetPasswordArgs struct {
	Email    string
	Password string
	Code     string
}

func getResetPwdAPILimitKey(email string) string {
	return fmt.Sprintf("auth:resetPassword:%s:limit", email)
}

func (QueryResolver) ResetPassword(ctx context.Context, args resetPasswordArgs) (authResponse, error) {
	resp := authResponse{}

	res, err := db.Limiter.Allow(ctx, getResetPwdAPILimitKey(args.Email), redis_rate.PerMinute(3))
	if err != nil {
		return resp, err
	}

	if res.Remaining <= 0 {
		return resp, errors.New("too many request")
	}

	var code string
	if err := db.Cache.Get(ctx, getResetTempCodeKey(args.Email), &code); err != nil {
		return resp, err
	}

	if code != args.Code {
		return resp, errors.New("code invalid")
	}

	u := model.User{
		Email: args.Email,
	}

	if err := u.LoadByEmail(); err != nil {
		return resp, err
	}

	resp.user = u
	resp.requestUserID = -1

	pwd := utils.Sha256Encode(args.Password)
	if err := u.Update("", nil, nil, &pwd, nil); err != nil {
		return resp, err
	}
	return resp, nil
}

func (QueryResolver) RemoveMyAccount(ctx context.Context) (bool, error) {
	if err := ensureLoggedIn(ctx); err != nil {
		return false, NewGraphQLHttpError(http.StatusUnauthorized, err)
	}
	userid := ctx.Value("userId").(int)

	jb, err := worker.WorkerProducer.EnqueueContext(ctx, worker.NewTaskDestroyUserAccount(userid), asynq.ProcessIn(time.Hour*24))

	if err != nil {
		return false, err
	}

	err = db.Cache.Set(&cache.Item{
		Ctx:   ctx,
		Key:   worker.GetCancelJobIDKey(userid),
		Value: jb.ID,
		TTL:   time.Hour * 24,
	})
	if err != nil {
		return false, err
	}

	return true, nil
}
