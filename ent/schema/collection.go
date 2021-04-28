package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// Collection holds the schema definition for the Collection entity.
type Collection struct {
	ent.Schema
}

func (Collection) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "collections"},
	}
}

func (Collection) Fields() []ent.Field {
	return []ent.Field{
		field.Int("clippingId").StorageKey("clip_id"),
		field.Int("userId").StorageKey("user_id"),

		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			Immutable(),
	}
}

// Edges of the Clipping.
func (Collection) Edges() []ent.Edge {
	return nil
}
