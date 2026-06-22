package schema

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/externalaccount"
	"github.com/clippingkk/clippingkk-api/ent/user"
	"github.com/clippingkk/clippingkk-api/ent/web3address"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/getsentry/sentry-go"
	"github.com/go-redis/cache/v9"
	"github.com/gofrs/uuid"
	"github.com/hibiken/asynq"
	"github.com/sirupsen/logrus"
)

type authArgs struct {
	Email            string
	Pwd              string
	CfTurnstileToken string
}

type userResponse struct {
	user              model.User
	requestUserID     int
	recentsPagination pagination
}

type authResponse struct {
	user          model.User
	requestUserID int
	isFrom3rdPart bool
	isNewUser     bool
}

type signupPayload struct {
	Payload struct {
		Email    string
		Password string
		Otp      string
	}
}

func getUserRequestLimitRedisKey(fp string) string {
	return fmt.Sprintf("auth:signup:count:%s", fp)
}

func getUserIDBy(code string) string {
	return fmt.Sprintf("auth:signup:mail:%s", code)
}

type loginV3Payload struct {
	Payload struct {
		Email string
		Otp   string
	}
}

// LoginV3 is the latest login flow
// 1. check emailed otp
// 2. if has account - login
// 3. if not - signup, and client should do signup process
func (QueryResolver) LoginV3(ctx context.Context, payload loginV3Payload) (res authResponse, err error) {
	if len(payload.Payload.Email) < 3 {
		err = NewGraphQLHttpError(http.StatusBadRequest, errors.New("email invalid"))
		return
	}

	var otpVal string
	err = db.Cache.Get(ctx, model.GenerateOTPKey(payload.Payload.Email), &otpVal)
	if err != nil {
		if errors.Is(err, cache.ErrCacheMiss) {
			err = NewGraphQLHttpError(http.StatusBadRequest, errors.New("One Time Passcode not found"))
		}
		return res, err
	}
	if otpVal != payload.Payload.Otp {
		err = NewGraphQLHttpError(http.StatusBadRequest, errors.New("One Time Passcode is invalid, please check your email box(maybe in spam box 😂)"))
		return
	}

	tx, err := model.EntClient.Tx(ctx)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return res, err
	}

	exist, err := tx.
		User.
		Query().
		Where(user.Email(payload.Payload.Email)).
		Where(user.DeletedAtIsNil()).
		Exist(ctx)
	if err != nil {
		tx.Rollback()
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}
	u2 := &model.User{}
	if exist {
		u, err := tx.User.Query().Where(user.Email(payload.Payload.Email)).Only(ctx)
		if err != nil {
			tx.Rollback()
			err = NewGraphQLHttpError(http.StatusInternalServerError, err)
			return res, err
		}
		u2.FromEnt(u)
	} else {
		res.isNewUser = true
		u, err := tx.
			User.
			Create().
			SetName(fmt.Sprintf("user-%d", time.Now().Unix())).
			SetEmail(payload.Payload.Email).
			SetPwd(utils.Sha256Encode(randString(32))).
			SetAvatar("").
			SetChecked(true).
			Save(ctx)
		if err != nil {
			tx.Rollback()
			err = NewGraphQLHttpError(http.StatusInternalServerError, err)
			return res, err
		}
		u2.FromEnt(u)
	}
	err = tx.Commit()
	res.user = *u2
	res.requestUserID = u2.ID
	return
}

func (QueryResolver) Signup(ctx context.Context, payload signupPayload) (res authResponse, err error) {
	args := payload.Payload

	var otpVal string
	err = db.Cache.Get(ctx, model.GenerateOTPKey(payload.Payload.Email), &otpVal)
	if err != nil {
		if errors.Is(err, cache.ErrCacheMiss) {
			err = errors.New("One Time Passcode not found")
		}
		return
	}
	if otpVal != payload.Payload.Otp {
		err = errors.New("One Time Passcode is invalid, please check your email box(maybe in spam box 😂)")
		return
	}

	user, err := model.EntClient.
		User.
		Create().
		SetName(fmt.Sprintf("user-%d", time.Now().Unix())).
		SetEmail(payload.Payload.Email).
		SetPwd(utils.Sha256Encode(args.Password)).
		SetAvatar("").
		SetChecked(true).
		Save(ctx)

	if err != nil {
		return
	}

	u, _ := uuid.NewV4()
	code := u.String()

	db.Redis.Set(ctx, getUserIDBy(code), user.ID, time.Hour*3*24)
	err = mailService.Send(args.Email, code)
	if err != nil {
		sentry.CaptureException(err)
		logrus.Println("send mail error with: ", err.Error())
	}

	// 24h 后如果未认证则删除账户
	jb, err := worker.WorkerProducer.EnqueueContext(ctx, worker.NewTaskDestroyUserIfNotValid(user.ID), asynq.ProcessIn(time.Hour*24))
	logrus.Infoln("the user will be deleted if invalid", jb.ID, err)

	u2 := &model.User{}
	u2.FromEnt(user)

	res.user = *u2
	res.requestUserID = user.ID
	return res, nil
}

// 取消删除账户的操作
func cancelDeleteAccount(ctx context.Context, id int) error {
	return db.Cache.Delete(ctx, worker.GetCancelJobIDKey(id))
}

func (QueryResolver) Auth(ctx context.Context, args authArgs) (resp authResponse, err error) {
	ctxVals := ctx.Value(model.GinGraphQLContextKey).(model.GinGraphQLContextType)

	_, err = cfTurnstile.Verify(ctx, args.CfTurnstileToken, &ctxVals.IP)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusBadRequest, errors.New("cloudflare turnstile verify failed"))
		return
	}

	uu, err := model.
		EntClient.
		User.
		Query().
		Where(
			user.Email(strings.ToLower(args.Email)),
			user.Pwd(utils.Sha256Encode(args.Pwd)),
			user.DeletedAtIsNil(),
		).
		Only(ctx)

	if err != nil {
		err = NewGraphQLHttpError(http.StatusBadRequest, err)
		return
	}

	if !uu.Checked {
		err = NewGraphQLHttpError(http.StatusForbidden, errors.New("please check email to finish signup"))
		return
	}

	go cancelDeleteAccount(ctx, uu.ID)

	u := &model.User{}
	u.FromEnt(uu)
	resp.user = *u
	resp.requestUserID = uu.ID
	return resp, nil
}

type authByPhoneArgs struct {
	Phone string
	Code  string
}

func (QueryResolver) AuthByPhone(ctx context.Context, args authByPhoneArgs) (res authResponse, err error) {
	// TODO: rate limit
	if err := lcServcie.VerifySmsCode(args.Phone, args.Code); err != nil {
		return res, err
	}

	phone := args.Phone

	// mobile phone from china
	if strings.HasPrefix(phone, "1") && len(phone) == 11 {
		phone = "86" + phone
	}
	// ignore first +
	phone = strings.TrimPrefix(phone, "+")

	u, err := model.EntClient.User.Query().Where(user.Phone(phone)).Only(ctx)

	if err != nil {
		// 未找到则自动创建
		if !ent.IsNotFound(err) {
			return res, err
		}

		maskedPhone := utils.MaskPhone(phone, 5, 3)
		newUserName := randString(6)
		uu, exp := model.
			EntClient.
			User.
			Create().
			SetEmail(fmt.Sprintf("phone.%s@annatarhe.com", maskedPhone)).
			SetName("user." + newUserName).
			SetPhone(phone).
			SetPwd("phone_user").
			SetChecked(true).
			Save(ctx)

		if exp != nil {
			return res, exp
		}
		u = uu
	}

	ou := &model.User{}
	ou.FromEnt(u)
	go cancelDeleteAccount(ctx, u.ID)

	res.user = *ou
	res.requestUserID = ou.ID
	return res, nil
}

func (QueryResolver) BindPhone(ctx context.Context, args authByPhoneArgs) (res userResponse, err error) {
	userID := ctx.Value("userId").(int)
	if err := lcServcie.VerifySmsCode(args.Phone, args.Code); err != nil {
		return res, err
	}

	phone := args.Phone

	// mobile phone from china
	if strings.HasPrefix(phone, "1") && len(phone) == 11 {
		phone = "86" + phone
	}
	// ignore first +
	phone = strings.TrimPrefix(phone, "+")

	exist, err := model.
		EntClient.
		User.
		Query().
		Where(user.Phone(phone)).
		Exist(ctx)
	if err != nil {
		return res, err
	}
	if exist {
		return res, NewGraphQLHttpError(http.StatusConflict, errors.New("手机号已被绑定，如有问题请联系 iamhele1994@gmail.com"))
	}

	u, err := model.
		EntClient.
		User.
		Query().
		Where(user.ID(userID)).
		Only(ctx)
	if err != nil {
		return res, err
	}

	// 已经绑定了手机号
	if len(u.Phone) > 5 {
		return res, NewGraphQLHttpError(http.StatusConflict, errors.New("binded already"))
	}

	// FIXME: there should be use the previous account and remove current one.
	u, err = model.EntClient.
		User.
		UpdateOne(u).
		SetPhone(phone).
		Save(ctx)
	if err != nil {
		return res, err
	}

	res.requestUserID = userID
	uu := &model.User{}
	uu.FromEnt(u)
	res.user = *uu
	return
}

type mpAuthArgs struct {
	Code string
}

type inputMeQueryPagination struct {
	Recents *pagination
}

type meArgs struct {
	ID         *int32
	Domain     *string
	Pagination *inputMeQueryPagination
}

func isRequesterMe(ctx context.Context, id int) bool {
	userID := ctx.Value("userId").(int)
	return userID == id
}

func (QueryResolver) Me(ctx context.Context, args meArgs) (resp userResponse, err error) {
	stat := model.EntClient.User.Query()
	if args.Domain != nil && *args.Domain != "" {
		stat.Where(user.Domain(*args.Domain))
	} else {
		uid := -1
		if args.ID != nil {
			uid = int(*args.ID)
		}
		if args.ID == nil {
			userIDVal := ctx.Value("userId")
			if userIDVal == nil {
				err = NewGraphQLHttpError(http.StatusUnauthorized, errors.New("unauthorized"))
				return
			}

			userID, ok := userIDVal.(int)
			if !ok {
				err = NewGraphQLHttpError(http.StatusUnauthorized, errors.New("unauthorized"))
				return
			}
			uid = userID
		}

		if uid <= 0 {
			err = NewGraphQLHttpError(http.StatusUnauthorized, errors.New("unauthorized"))
			return
		}

		stat.Where(user.ID(int(uid)))
	}
	uu, err := stat.Only(ctx)

	if err != nil {
		err = NewGraphQLHttpError(http.StatusNotFound, err)
		return
	}
	if !uu.Checked {
		err = NewGraphQLHttpError(http.StatusForbidden, errors.New("please check email to finish signup"))
		return
	}

	recentsPagination := pagination{
		Limit: 10,
	}

	if args.Pagination != nil && args.Pagination.Recents != nil {
		recentsPagination = *args.Pagination.Recents
	}

	resp.requestUserID = uu.ID
	u := model.User{}
	u.FromEnt(uu)
	resp.user = u
	resp.recentsPagination = recentsPagination
	return resp, nil
}

func (a authResponse) Token() string {
	expireAt := time.Now().Add(time.Hour * 24 * 180)
	token, _ := utils.TokenGenerator(a.user.ID, expireAt)
	return token
}
func (a authResponse) User() userResponse {
	return userResponse{
		requestUserID: a.requestUserID,
		user:          a.user,
	}
}

func (a authResponse) NoAccountFrom3rdPart() bool {
	return a.user.ID == 0 && a.isFrom3rdPart
}
func (a authResponse) IsNewUser() bool {
	return a.isNewUser
}

func (QueryResolver) ClaimAPIKey(ctx context.Context, args claimAPIKeyArgs) (string, error) {
	if err := ensureLoggedIn(ctx); err != nil {
		return "", err
	}
	content, err := utils.TokenParser(args.Token)

	if err != nil {
		return "", err
	}

	userID := ctx.Value("userId").(int)
	if userID != content.ID {
		return "", NewGraphQLHttpError(http.StatusForbidden, errors.New("Not your token"))
	}

	key := utils.GetKeyFromUserEmail(config.GetRuntimeConfig().WechatSecret)
	result, err := utils.Encrypt(
		key,
		[]byte(base64.StdEncoding.EncodeToString([]byte(args.Token))),
	)

	if err != nil {
		return "", err
	}

	encryptedData := base64.StdEncoding.EncodeToString(result)
	return encryptedData, nil
}

type externalInfoResponse struct {
	userId   int
	external ent.ExternalAccount
}

func (u userResponse) ExternalInfo(ctx context.Context) (res externalInfoResponse, err error) {
	res.userId = u.user.ID
	if !isRequesterMe(ctx, u.user.ID) {
		err = errors.New("permission deny")
		return
	}
	ea, err := model.
		EntClient.
		ExternalAccount.
		Query().
		Where(externalaccount.UserId(u.user.ID)).
		Only(ctx)

	if err != nil && ent.IsNotFound(err) {
		err = nil
		return
	}

	if err != nil {
		return
	}

	res.external = *ea
	return
}

func (e externalInfoResponse) GithubBound() bool {
	return e.external.GithubAccessToken != ""
}
func (e externalInfoResponse) AppleUnique() string {
	return e.external.AppleUnique
}
func (e externalInfoResponse) Address(ctx context.Context) (result []string, err error) {
	addrs, err := model.
		EntClient.
		Web3Address.
		Query().
		Where(web3address.HasOwnerWith(user.ID(e.userId))).
		All(ctx)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}
	if len(addrs) == 0 {
		return
	}
	for _, x := range addrs {
		result = append(result, x.Address)
	}
	return
}
