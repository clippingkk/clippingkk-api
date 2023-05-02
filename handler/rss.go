package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/clipping"
	"github.com/clippingkk/clippingkk-api/model"
	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/feeds"
	"github.com/sirupsen/logrus"
)

// 无鉴权，公开
func rssUserRecentClippings(c *gin.Context) {
	hub := sentrygin.GetHubFromContext(c)
	uidStr, ok := c.Params.Get("uid")

	if !ok {
		c.XML(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: "user id not found",
		})
		return
	}

	uid, err := strconv.Atoi(uidStr)
	if err != nil {
		c.XML(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: err.Error(),
		})
		return
	}

	u, err := model.EntClient.User.Get(c.Request.Context(), uid)
	if err != nil {
		c.XML(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	// primium user can display 100 clippings
	// free user just 30 rows
	limit := 30
	if u.PremiumEndAt != nil && u.PremiumEndAt.After(time.Now()) {
		limit = 100
	}

	cs, err := model.EntClient.Clipping.Query().
		Where(clipping.CreatedBy(uid)).
		Where(clipping.Visible(true)).
		Order(ent.Desc(clipping.FieldID)).
		Limit(limit).
		Offset(0).
		All(c.Request.Context())

	if err != nil {
		c.XML(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	feed := &feeds.Feed{
		Title:       fmt.Sprintf("%s 的摘录", u.Name),
		Link:        &feeds.Link{Href: fmt.Sprintf("https://clippingkk.annatarhe.com/dash/%d/profile", uid)},
		Description: u.Bio,
		Author:      &feeds.Author{Name: u.Name, Email: u.Email},
		Created:     u.CreatedAt,
	}

	feedsList := make([]*feeds.Item, 0)

	for _, c := range cs {
		feedsList = append(feedsList, &feeds.Item{
			Title: c.Title,
			Link: &feeds.Link{
				Href: fmt.Sprintf("https://clippingkk.annatarhe.com/dash/%d/clippings/%d", uid, c.ID),
			},
			Description: c.Content,
			Author:      &feeds.Author{Name: "", Email: ""},
			Created:     c.CreatedAt,
		})
	}

	feed.Items = feedsList

	c.Writer.Header().Set("content-type", "application/rss+xml")

	if err := feed.WriteAtom(c.Writer); err != nil {
		logrus.Errorln(err)
		hub.CaptureException(err)
	}
}
