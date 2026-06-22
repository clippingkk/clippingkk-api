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
	"github.com/getsentry/sentry-go"
	"github.com/hibiken/asynq"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// MpAuth
func (*QueryResolver) MpAuth(ctx context.Context, args mpAuthArgs) (authResponse, error) {
	res := authResponse{}
	resp, err := wechatService.Login(args.Code)
	if err != nil {
		return res, err
	}

	external := &model.ExternalAccount{
		WechatOpenID: resp.OpenID,
		// WechatUser:   nil,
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
		Avatar:    "",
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

func (*QueryResolver) WechatBindKey(ctx context.Context) (string, error) {
	userID := ctx.Value("userId").(int)

	u := model.User{ID: userID}
	if err := u.FetchByID(); err != nil {
		return "", err
	}

	key := utils.GetKeyFromUserEmail(config.GetRuntimeConfig().WechatSecret)
	result, err := utils.Encrypt(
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

func (QueryResolver) WechatBindByKey(ctx context.Context, args wechatBindByKeyArgs) (authResponse, error) {
	// distribute lock here
	res := authResponse{}
	// 当前用小程序登录的用户的 userId，之后要被删掉的
	userID := ctx.Value("userId").(int)

	locker, err := db.DistributedLocker.Obtain(ctx, fmt.Sprintf("lock:wechat:bind:%d", userID), time.Minute, nil)

	if err != nil {
		return res, err
	}
	defer locker.Release(ctx)

	currentUser := &model.User{
		ID: userID,
	}

	if err := currentUser.LoadByID(currentUser.ID); err != nil {
		return res, err
	}

	// 如果已经绑定过了，这里不再绑定直接返回
	if !currentUser.IsMPEmail() {
		res.user = *currentUser
		res.requestUserID = userID
		return res, nil
	}

	key := utils.GetKeyFromUserEmail(config.GetRuntimeConfig().WechatSecret)
	d, err := base64.
		StdEncoding.
		DecodeString(args.Key)

	if err != nil {
		return res, err
	}

	r, err := utils.Decrypt(key, d)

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

	// 这里拿到了需要绑定的 user id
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
		_, err := worker.WorkerProducer.EnqueueContext(ctx, worker.NewTaskCancelWechatBind(u.Email), asynq.ProcessIn(time.Hour))

		if err != nil {
			sentry.CaptureException(err)
		}
	}

	res.user = *u

	return res, nil
}
