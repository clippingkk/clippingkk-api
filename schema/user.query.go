package schema

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/clipping"
	"github.com/clippingkk/clippingkk-api/ent/comment"
	"github.com/clippingkk/clippingkk-api/ent/device"
	"github.com/clippingkk/clippingkk-api/ent/user"
	"github.com/clippingkk/clippingkk-api/ent/userconnects"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/go-redis/cache/v9"
	"gorm.io/gorm"
)

func (u userResponse) ID() int32 {
	return int32(u.user.ID)
}

func (u userResponse) Name() string {
	return u.user.Name
}
func (u userResponse) Email() string {
	return u.user.Email
}
func (u userResponse) Phone() string {
	return utils.MaskPhone(u.user.Phone, 5, 3)
}
func (u userResponse) Password() string {
	return ""
}
func (u userResponse) Avatar() string {
	return u.user.Avatar
}

func (u userResponse) Bio() string {
	return u.user.Bio
}

func (u userResponse) Domain() string {
	return u.user.Domain
}

func (u userResponse) Checked() bool {
	return u.user.Checked
}

func (u userResponse) PremiumEndAt() string {
	if u.user.PremiumEndAt == nil {
		return time.Time{}.Format(time.RFC3339)
	}
	return u.user.PremiumEndAt.Format(time.RFC3339)
}
func (u userResponse) CreatedAt() string {
	return u.user.CreatedAt.Format(time.RFC3339)
}
func (u userResponse) UpdatedAt() string {
	return u.user.UpdatedAt.Format(time.RFC3339)
}
func (u userResponse) WechatOpenID(ctx context.Context) (string, error) {
	if !isRequesterMe(ctx, u.requestUserID) {
		return "", nil
	}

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
func (u userResponse) AppleUnique(ctx context.Context) (string, error) {
	if !isRequesterMe(ctx, u.requestUserID) {
		return "", nil
	}
	ea := &model.ExternalAccount{
		UserID: u.user.ID,
	}

	if err := ea.LoadByUserID(); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}

	return "", nil
	// return ea.AppleUnique, nil
}

// 当前登录的用户，是不是此用户的粉丝
func (u userResponse) IsFan(ctx context.Context) (bool, error) {
	if isRequesterMe(ctx, u.requestUserID) {
		return true, nil
	}
	userID := ctx.Value("userId").(int)

	isFan, err := model.EntClient.UserConnects.Query().
		Where(userconnects.Owner(userID)).
		Where(userconnects.ConnectType(0)).
		Where(userconnects.Target(u.requestUserID)).
		Exist(ctx)

	return isFan, err
}
func (u userResponse) Followers(ctx context.Context) (result []userResponse, err error) {
	whoFollowThisGuy, err := model.EntClient.UserConnects.Query().
		Where(userconnects.Target(u.user.ID)).
		Where(userconnects.ConnectType(0)).
		Order(ent.Desc(userconnects.FieldID)).
		Limit(10).
		Select(userconnects.FieldOwner).
		Ints(ctx)

	if err != nil {
		return
	}

	us, err := model.EntClient.User.
		Query().
		Where(user.IDIn(whoFollowThisGuy...)).
		All(ctx)
	if err != nil {
		return
	}

	for _, ul := range us {
		mu := model.User{
			ID:        ul.ID,
			Name:      ul.Name,
			Email:     ul.Email,
			Avatar:    ul.Avatar,
			Phone:     ul.Phone,
			Pwd:       ul.Pwd,
			Checked:   ul.Checked,
			Bio:       ul.Bio,
			CreatedAt: ul.CreatedAt,
			UpdatedAt: ul.UpdatedAt,
			DeletedAt: ul.DeletedAt,
		}
		result = append(result, userResponse{
			user:          mu,
			requestUserID: u.requestUserID,
		})
	}
	return
}
func (u userResponse) Recents(ctx context.Context) ([]clippingResponse, error) {
	resp := make([]clippingResponse, 0)
	var visible *bool

	if isRequesterMe(ctx, u.requestUserID) {
		v := true
		visible = &v
	}

	lastID := 1 << 30

	if u.recentsPagination.LastID != nil {
		lastID = int(*u.recentsPagination.LastID)
	}

	// 自己可以看到所有的摘录，别人只能看到公开的
	stat := model.
		EntClient.
		Clipping.
		Query().
		Where(clipping.IDLT(lastID)).
		Where(clipping.CreatedBy(u.user.ID)).
		Where(clipping.DeletedAtIsNil())

	if visible != nil {
		stat = stat.Where(clipping.Visible(*visible))
	}

	cs, err := stat.
		Limit(int(u.recentsPagination.Limit)).
		Order(ent.Desc(clipping.FieldCreatedAt)).
		All(ctx)

	if err != nil {
		return resp, err
	}

	for _, c := range cs {
		mc := &model.Clipping{}
		mc.From(c)
		resp = append(resp, clippingResponse{
			Clipping: *mc,
			Limit:    20,
			LastID:   1 << 30,
		})
	}

	return resp, nil
}

func (u userResponse) Comments(ctx context.Context) ([]commentResponse, error) {
	result := make([]commentResponse, 0)

	resp, err := model.EntClient.Comment.Query().
		Where(comment.CreatedBy(u.user.ID)).
		Where(comment.Enabled(true)).
		Where(comment.IDLT(1 << 30)).
		Order(ent.Desc(comment.FieldID)).
		Limit(20).
		All(ctx)

	if err != nil {
		return result, err
	}

	for _, comment := range resp {
		result = append(result, commentResponse{
			comment: comment,
		})
	}

	return result, nil
}

type commentListArgs struct {
	Pagination *pagination
}

func (u userResponse) CommentList(ctx context.Context, args commentListArgs) commentListResponse {
	return commentListResponse{
		stat: model.EntClient.Comment.Query().
			Where(comment.CreatedBy(u.user.ID)).
			Where(comment.Enabled(true)).
			Order(ent.Desc(comment.FieldID)),
		pagination: args.Pagination,
	}
}

func (u userResponse) ClippingsCount(ctx context.Context) (int32, error) {
	count, err := model.FetchClippingsCount(ctx, u.user.ID)

	if err != nil {
		return int32(0), err
	}

	return int32(count), nil
}

func (u userResponse) BooksCount(ctx context.Context) (int32, error) {
	count, err := model.EntClient.
		Clipping.
		Query().
		Where(clipping.CreatedBy(u.user.ID)).
		Where(clipping.BookIdNotIn("", "0")).
		Where(clipping.DeletedAtIsNil()).
		Modify(func(s *sql.Selector) {
			s.Select(
				sql.As(
					sql.Count(sql.Distinct(clipping.FieldBookId)),
					"c",
				),
			)
		}).
		Int(ctx)

	if err != nil {
		return int32(0), NewGraphQLHttpError(http.StatusInternalServerError, err)
	}

	return int32(count), nil
}

func (u userResponse) PersonalityByAI(ctx context.Context) (resp string, err error) {
	if err = middlewareAI(ctx); err != nil {
		return
	}
	userID := ctx.Value("userId").(int)
	lang := ctx.Value("lang").(string)

	allDoubanIDs, err := getLatestReadingBooks(ctx, userID, paginationLegacy{
		Limit:  10,
		Offset: 0,
	})

	if err != nil {
		return
	}

	books, err := wenquService.GetBooks(ctx, allDoubanIDs)
	if err != nil {
		return
	}

	uidStr := strconv.Itoa(userID)
	resp, err = promptpalService.Personality(ctx, books, lang, &uidStr)
	return
}

type claimAPIKeyArgs struct {
	Token string
}

type userAnalysisTimelineRowResponse struct {
	DoubanID string
	FirstRow ent.Clipping
	LastRow  ent.Clipping
	Count    int
}

func (u userAnalysis) TimelineLastYear(ctx context.Context) (result []userAnalysisTimelineRowResponse, err error) {
	cacheKey := fmt.Sprintf("app:%d:analysis:%d", u.user.ID, time.Now().Year())
	db.Cache.Get(ctx, cacheKey, &result)
	if len(result) > 0 {
		return
	}

	bookIDs, err := model.
		EntClient.
		Clipping.
		Query().
		Where(clipping.BookIdNotIn("", "0")).
		Where(func(s *sql.Selector) {
			s.Where(
				sql.ExprP(
					fmt.Sprintf(
						"%s BETWEEN %s AND %s", clipping.FieldCreatedAt, "now() - interval '2 year'", "now()"),
				),
			)
		}).
		GroupBy(clipping.FieldBookId).
		Strings(ctx)
	if err != nil {
		return
	}

	for _, bid := range bookIDs {
		firstRow, err := model.
			EntClient.
			Clipping.
			Query().
			Order(ent.Asc(clipping.FieldCreatedAt)).
			First(ctx)
		if err != nil {
			return result, err
		}
		lastRow, err := model.
			EntClient.
			Clipping.
			Query().
			Order(ent.Desc(clipping.FieldCreatedAt)).
			First(ctx)
		if err != nil {
			return result, err
		}
		count, err := model.
			EntClient.
			Clipping.
			Query().
			Count(ctx)
		if err != nil {
			return result, err
		}
		result = append(result, userAnalysisTimelineRowResponse{
			DoubanID: bid,
			FirstRow: *firstRow,
			LastRow:  *lastRow,
			Count:    count,
		})
	}

	go db.Cache.Set(&cache.Item{
		Ctx:   ctx,
		Key:   cacheKey,
		Value: result,
		TTL:   time.Hour * 24,
	})
	return
}

func (u userAnalysisTimelineRowResponse) BookDoubanID() string {
	return u.DoubanID
}
func (u userAnalysisTimelineRowResponse) ClippingsCount() int32 {
	return int32(u.Count)
}
func (u userAnalysisTimelineRowResponse) StartAt() string {
	return u.FirstRow.CreatedAt.Format(time.RFC3339)
}
func (u userAnalysisTimelineRowResponse) LastAt() string {
	return u.LastRow.CreatedAt.Format(time.RFC3339)
}

type deviceInfoResponse struct {
	di ent.Device
}

func (u userResponse) Devices(ctx context.Context) (result []deviceInfoResponse, err error) {
	if !isRequesterMe(ctx, u.user.ID) {
		err = errors.New("permission deny")
		return
	}
	devices, err := model.EntClient.Device.
		Query().
		Where(device.UserId(u.user.ID)).
		All(ctx)

	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	for _, di := range devices {
		result = append(result, deviceInfoResponse{
			di: *di,
		})
	}
	return

}

func (d deviceInfoResponse) DeviceId() string {
	return d.di.DeviceId
}
func (d deviceInfoResponse) DeviceName() string {
	return d.di.DeviceName
}
func (d deviceInfoResponse) AppVersion() string {
	return d.di.AppVersion
}
func (d deviceInfoResponse) IosDeviceToken() string {
	return d.di.IosDeviceToken
}
func (d deviceInfoResponse) Os() string {
	return string(d.di.Os)
}
func (d deviceInfoResponse) OsVersion() string {
	return d.di.OsVersion
}

func (d deviceInfoResponse) CreatedAt() string {
	return d.di.CreateTime.Format(time.RFC3339)
}
