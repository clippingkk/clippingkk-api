package handler

import (
	"context"

	"github.com/clippingkk/clippingkk-api/middleware"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/clippingkk/clippingkk-api/schema"
	"github.com/gin-gonic/gin"
	"github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/relay"
	"github.com/kataras/iris/v12"
	"github.com/newrelic/go-agent/v3/integrations/nrgraphgophers"
	"github.com/newrelic/go-agent/v3/newrelic"
)

type GraphqlHandler struct {
	Ctx             iris.Context
	nr              *newrelic.Application
	ClippingService model.ClippingService
	UserService     model.UserService
}

var s = graphql.MustParseSchema(
	schema.String(),
	&schema.QueryResolver{},
	graphql.Tracer(nrgraphgophers.NewTracer()),
)

var relayHandler = &relay.Handler{Schema: s}

// GetByClipping will return comments that belongs to this clipping
func (g *GraphqlHandler) Post() {
	userid := middleware.AuthToken(g.Ctx)
	ctx := context.WithValue(g.Ctx.Request().Context(), "userid", userid)
	relayHandler.ServeHTTP(g.Ctx.ResponseWriter(), g.Ctx.Request().WithContext(ctx))
}

func GraphqlPlaygroundHandler(c *gin.Context) {
	c.Writer.Header().Set("content-type", "text/html")
	h, _ := Asset("graphql.html")
	c.Writer.Write(h)
}
