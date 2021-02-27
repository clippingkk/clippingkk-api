package schema

import (
	"context"
	"strconv"
	"time"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/getsentry/sentry-go"
	"github.com/sirupsen/logrus"
)

type userAnalysis struct {
	user          model.User
	requestuserID int
}

//   updateUserProfile(
//     avatar: String,
//     bio: String
//   ): User!

type updateUserProfileArgs struct {
	Avatar *string
	Bio    *string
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
		return response, err
	}

	if err := imageService.DeleteImage(u.Avatar); err != nil {
		logrus.Errorln(err)
		sentry.WithScope(func(scope *sentry.Scope) {
			scope.SetUser(sentry.User{
				Email:    u.Email,
				ID:       strconv.Itoa(u.ID),
				Username: u.Name,
			})
			scope.SetExtra("avatar", u.Avatar)
			sentry.CaptureException(err)
		})
	}

	err := u.Update(args.Avatar, args.Bio)
	if err != nil {
		return response, err
	}

	response.user = *u
	return response, nil
}

func (u userResponse) Analysis() userAnalysis {
	return userAnalysis{
		user:          u.user,
		requestuserID: u.requestUserID,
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
		return result, err
	}

	for _, v := range resp {
		result = append(result, analysisDataItem{
			date:  v.YearMonth,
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

func (u userResponse) Recent3mReadings() ([]string, error) {
	// 3 个月以内的书
	bookIDs, err := u.user.RecentReadings(-time.Hour * 24 * 30 * 3)

	return bookIDs, err
}
