package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// WebHook holds the schema definition for the WebHook entity.
type WebHook struct {
	ent.Schema
}

// Fields of the WebHook.
func (WebHook) Fields() []ent.Field {
	return []ent.Field{
		// 谁的 hooks
		field.Int("owner"),
		// 0: 创建 clippings 后
		field.Int("step"),
		field.String("hookUrl"),
	}
}

func (WebHook) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("owner", "step").Unique(),
	}
}

// Edges of the WebHook.
func (WebHook) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("records", WebHookRecord.Type),
	}
}
