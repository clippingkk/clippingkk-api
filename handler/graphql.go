package handler

import (
	_ "embed"

	"github.com/clippingkk/clippingkk-api/schema"
	"github.com/gin-gonic/gin"
	"github.com/graph-gophers/graphql-go"
	"github.com/uptrace/opentelemetry-go-extra/otelgraphql"
)

var s = graphql.MustParseSchema(
	schema.String(),
	&schema.QueryResolver{},
	// graphql.Tracer(nrgraphgophers.NewTracer()),
	graphql.Tracer(otelgraphql.NewTracer()),
)

//go:embed graphql.html
var graphqliTemplate []byte

// GetByClipping will return comments that belongs to this clipping
func GraphqlPlaygroundHandler(c *gin.Context) {
	c.Writer.Header().Set("content-type", "text/html")
	c.Writer.Write(graphqliTemplate)
}
