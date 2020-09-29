package schema

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/clippingkk/clippingkk-api/worker"
	"github.com/getsentry/raven-go"
	"github.com/go-redis/redis"
	"github.com/gofrs/uuid"
	"github.com/google/go-github/github"
	"github.com/jrallison/go-workers"
	"github.com/sirupsen/logrus"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

type authArgs struct {
	Email string
	Pwd   string
}

type userResponse struct {
	user model.User
}

type authResponse struct {
	user model.User
}

type signupPayload struct {
	Payload struct {
		Email       string
		Password    string
		Name        string
		AvatarUrl   string
		FingerPrint string
	}
}

func getUserRequestLimitRedisKey(fp string) string {
	return fmt.Sprintf("auth:signup:count:%s", fp)
}

func getUserIDBy(code string) string {
	return fmt.Sprintf("auth:signup:mail:%s", code)
}

func (_ *QueryResolver) Signup(ctx context.Context, payload signupPayload) (authResponse, error) {
	args := payload.Payload
	var fpRequestCount int
	if err := db.Redis.Get(getUserRequestLimitRedisKey(args.FingerPrint)).Scan(&fpRequestCount); err == redis.Nil {
		fpRequestCount = 0
	}

	res := authResponse{}

	if fpRequestCount > 3 && !config.IsDev {
		return res, errors.New("too many request")
	}

	user := &model.User{
		Name:    args.Name,
		Email:   args.Email,
		Pwd:     args.Password,
		Avatar:  args.AvatarUrl,
		Checked: false,
	}

	if err := user.Create(); err != nil {
		return res, err
	}

	u, _ := uuid.NewV4()
	code := u.String()

	go func() {
		db.Redis.Set(getUserIDBy(code), user.ID, time.Hour*3*24)
		if err := mailService.Send(args.Email, code); err != nil {
			logrus.Println("send mail error with: ", err.Error())
		}
		logrus.Println("sent mail success")
	}()

	db.Redis.Incr(getUserRequestLimitRedisKey(args.FingerPrint))
	go db.Redis.Expire(getUserRequestLimitRedisKey(args.FingerPrint), time.Hour*24)

	logrus.Println(user.ID)
	// 24h 后如果未认证则删除账户
	jid, err := workers.EnqueueAt(worker.DESTROY_USER_IF_NOT_VALID, "Add", time.Now().Add(time.Hour*24), user.ID)
	logrus.Println("gogogo", jid, err)
	res.user = *user
	return res, nil
}

func (_ *QueryResolver) Auth(ctx context.Context, args authArgs) (authResponse, error) {
	u := &model.User{
		Email: args.Email,
		Pwd:   args.Pwd,
	}

	resp := authResponse{}

	if err := userService.Auth(u); err != nil {
		return resp, err
	}

	if !u.Checked {
		return resp, errors.New("please check email to finish signup")
	}

	resp.user = *u
	return resp, nil
}

type mpAuthArgs struct {
	Code string
}

// MpAuth
func (*QueryResolver) MpAuth(ctx context.Context, args mpAuthArgs) (authResponse, error) {
	res := authResponse{}
	resp, err := wechatService.Login(args.Code)
	if err != nil {
		return res, err
	}

	external := &model.ExternalAccount{
		WechatOpenID: resp.OpenID,
		WechatUser:   nil,
	}
	err = external.LoadByOpenID()

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return res, err
	}

	// 有 external 账户，所以肯定会找到对应的 user
	if err == nil {
		u := &model.User{
			ID: external.UserID,
		}

		if exp := u.LoadByID(u.ID); exp != nil {
			return res, exp
		}

		res.user = *u
		return res, nil
	}

	// 没有 external 账户，这里需要新建
	if exp := external.Create(); exp != nil {
		return res, exp
	}

	var user *model.User
	user = &model.User{
		Name:      "NULL",
		Email:     "wechat.mp." + external.WechatOpenID + "@clippingkk.annatarhe.com",
		Pwd:       "not_allow_to_login",
		Avatar:    "null",
		CreatedAt: time.Now(),
		Checked:   true,
		UpdatedAt: time.Now(),
	}

	if err := user.Create(); err != nil {
		logrus.Errorln(err)
		return res, err
	}
	if err := external.BindUserID(user.ID); err != nil {
		return res, err
	}
	external.UserID = user.ID
	res.user = *user
	return res, nil
}
func (*QueryResolver) GithubAuth(ctx context.Context, args mpAuthArgs) (authResponse, error) {
	res := authResponse{}
	response, err := model.GetGithubAccessToken(args.Code)

	if err != nil {
		return res, err
	}

	tc := oauth2.NewClient(ctx, oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: response.AccessToken},
	))

	client := github.NewClient(tc)
	user, _, err := client.Users.Get(ctx, "")

	if err != nil {
		return res, err
	}

	email := user.GetEmail()

	if email == "" {
		return res, errors.New("email not found")
	}

	u := &model.User{
		Email: email,
	}

	if err := u.LoadByEmail(); err != nil || u.ID == 0 {
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return res, err
		}

		u.Name = user.GetName()
		u.Pwd = "github_loged"
		u.Avatar = user.GetAvatarURL()
		u.Checked = true

		if exp := u.Create(); exp != nil {
			return res, exp
		}
	}

	ea := &model.ExternalAccount{
		UserID: u.ID,
	}

	err = ea.LoadByUserID()
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return res, err
	}

	// 没有记录的错误，新建用户
	if err != nil {
		ea.GithubAccessToken = response.AccessToken
		ea.GithubUser = nil
		if exp := ea.Create(); exp != nil {
			return res, exp
		}
	} else {
		// 已经通过微信登陆过了，只是更新
		ea.GithubAccessToken = response.AccessToken
		if exp := ea.UpdateGithub(); exp != nil {
			return res, exp
		}
	}

	res.user = *u
	return res, nil
}

type meArgs struct {
	ID int32
}

func (*QueryResolver) Me(ctx context.Context, args meArgs) (userResponse, error) {
	userID := ctx.Value("userId").(int)
	resp := userResponse{}

	if userID != int(args.ID) {
		return resp, errors.New("not allowed")
	}

	u := model.User{ID: int(args.ID)}
	err := u.FetchByID()

	if err != nil {
		return resp, err
	}
	if !u.Checked {
		return resp, errors.New("please check email to finish signup")
	}

	resp.user = u
	return resp, nil
}

func (a authResponse) Token() string {
	token, _ := utils.TokenGenerator(a.user.ID)
	return token
}
func (a authResponse) User() userResponse {
	return userResponse{
		user: a.user,
	}
}

func (u userResponse) ID() int32 {
	return int32(u.user.ID)
}

func (u userResponse) Name() string {
	return u.user.Name
}
func (u userResponse) Email() string {
	return u.user.Email
}
func (u userResponse) Password() string {
	return ""
}
func (u userResponse) Avatar() string {
	return u.user.Avatar
}
func (u userResponse) Checked() bool {
	return u.user.Checked
}
func (u userResponse) CreatedAt() string {
	return u.user.CreatedAt.Format(time.RFC3339)
}
func (u userResponse) UpdatedAt() string {
	return u.user.UpdatedAt.Format(time.RFC3339)
}
func (u userResponse) WechatOpenID() (string, error) {
	ea := &model.ExternalAccount{
		UserID: u.user.ID,
	}

	if err := ea.LoadByUserID(); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}

	return ea.WechatOpenID, nil
}
func (u userResponse) Recents() ([]clippingResponse, error) {
	resp := make([]clippingResponse, 0)

	cs, err := model.FetchClippings(u.user.ID, 10, 0)
	if err != nil {
		return resp, err
	}

	for _, c := range cs {
		resp = append(resp, clippingResponse{
			clipping: c,
		})
	}

	return resp, nil
}

func (u userResponse) ClippingsCount() (int32, error) {
	count, err := model.FetchClippingsCount(u.user.ID)

	if err != nil {
		return int32(0), err
	}

	return int32(count), nil
}

func (*QueryResolver) WechatBindKey(ctx context.Context) (string, error) {
	userID := ctx.Value("userId").(int)

	u := model.User{ID: userID}
	if err := u.FetchByID(); err != nil {
		return "", err
	}

	key := getKeyFromUserEmail(config.WECHAT_SECRET)
	result, err := encrypt(
		key,
		[]byte(base64.StdEncoding.EncodeToString([]byte(strconv.Itoa(userID)))),
	)

	if err != nil {
		return "", err
	}

	encryptedData := base64.StdEncoding.EncodeToString(result)
	return encryptedData, nil
}

type wechatBindByKeyArgs struct {
	Key string
}

func (*QueryResolver) WechatBindByKey(ctx context.Context, args wechatBindByKeyArgs) (authResponse, error) {
	userID := ctx.Value("userId").(int)
	res := authResponse{}
	key := getKeyFromUserEmail(config.WECHAT_SECRET)
	d, err := base64.
		StdEncoding.
		DecodeString(args.Key)

	if err != nil {
		return res, err
	}

	r, err := decrypt(key, d)

	if err != nil {
		return res, err
	}

	encryptedBase64edData := strings.Trim(string(r), " ")
	uidStr, err := base64.
		StdEncoding.
		DecodeString(encryptedBase64edData)

	if err != nil {
		return res, err
	}

	targetID, err := strconv.Atoi(string(uidStr))
	if err != nil {
		return res, err
	}

	u := &model.User{
		ID: targetID,
	}

	if err := u.FetchByID(); err != nil {
		return res, err
	}

	ea := &model.ExternalAccount{
		UserID: userID,
	}

	if err := ea.LoadByUserID(); err != nil {
		return res, err
	}

	if err := model.BindWechatToUser(ea, u); err != nil {
		return res, err
	}

	// 审核绑定则会在一小时后取消
	if u.Email == worker.AUDITING_EMAIL_FOR_WECHAT_MP {
		if _, err := workers.EnqueueAt(worker.CANCEL_WECHAT_BIND, "Add", time.Now().Add(time.Hour), u.Email); err != nil {
			raven.CaptureErrorAndWait(err, nil)
		}
	}

	res.user = *u

	return res, nil
}
