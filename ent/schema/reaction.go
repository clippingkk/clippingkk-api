package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// Reaction holds the schema definition for the Reaction entity.
type Reaction struct {
	ent.Schema
}

// Annotations of the User.
func (Reaction) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "reactions"},
	}
}

// Fields of the User.
func (Reaction) Fields() []ent.Field {
	return []ent.Field{
		field.String("symbol"),
		field.Int("creator"),
		// 0: clipping
		// 1: book
		// 2: profile
		field.Int("target").Default(0),
		field.Int("targetId").StorageKey("target_id").Default(-1),

		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			Immutable(),
		field.Time("deletedAt").Optional().StorageKey("deleted_at"),
	}
}

// Edges of the Reaction.
func (Reaction) Edges() []ent.Edge {
	return nil
}
