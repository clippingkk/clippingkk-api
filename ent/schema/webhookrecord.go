package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
)

// WebHookRecord holds the schema definition for the WebHookRecord entity.
type WebHookRecord struct {
	ent.Schema
}

func (WebHookRecord) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.Time{},
	}
}

// Fields of the WebHookRecord.
func (WebHookRecord) Fields() []ent.Field {
	return []ent.Field{
		// Request details
		field.String("requestMethod").Default("GET").StorageKey("request_method"),
		field.String("requestUrl").StorageKey("request_url"),
		field.
			JSON("requestHeaders", map[string]string{}).
			Default(map[string]string{}).
			StorageKey("request_headers"),
		field.Text("requestBody").Default("").StorageKey("request_body"),
		field.String("requestIP").Default("").StorageKey("request_ip"),

		// Response details
		field.Int("responseStatus").Default(0).StorageKey("response_status"),
		field.Text("responseHeaders").Default("{}").StorageKey("response_headers"),
		field.Text("responseBody").Default("").StorageKey("response_body"),

		// Metadata
		field.Time("startTime").Default(time.Now()),
		field.Time("endTime").Default(time.Now()),
		field.String("errorMessage").Default("").StorageKey("error_message"),

		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			Immutable(),
	}
}

// Indexes of the WebHookRecord.
func (WebHookRecord) Indexes() []ent.Index {
	return nil
}

// Edges of the WebHookRecord.
func (WebHookRecord) Edges() []ent.Edge {
	return []ent.Edge{
		edge.
			From("webhook", WebHook.Type).
			Ref("records").
			Unique(),
	}
}
