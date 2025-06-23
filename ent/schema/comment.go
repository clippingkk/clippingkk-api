package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// Comment holds the schema definition for the Comment entity.
type Comment struct {
	ent.Schema
}

func (Comment) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "comments"},
	}
}

func (Comment) Fields() []ent.Field {
	return []ent.Field{
		// clipping id
		field.Int("belongsTo").StorageKey("belongs_to"),
		// user id
		field.Int("createdBy").StorageKey("created_by"),
		field.Text("content"),
		field.Bool("enabled").Default(true),
		// reply to comment id
		field.Int("replyTo").Default(-1).StorageKey("reply_to"),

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
