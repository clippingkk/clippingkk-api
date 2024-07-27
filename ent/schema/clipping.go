package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Clipping holds the schema definition for the Clipping entity.
type Clipping struct {
	ent.Schema
}

// Annotations of the User.
func (Clipping) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "clippings"},
	}
}

func (Clipping) Fields() []ent.Field {
	return []ent.Field{
		field.String("title"),
		field.Text("content"),
		// douban id
		field.String("bookId").Default("").StorageKey("book_id"),
		field.String("pageAt").Default("").StorageKey("page_at"),
		field.String("dataId").StorageKey("data_id"),
		field.Int("seq").Default(0),
		field.Int("createdBy").StorageKey("created_by"),
		field.Bool("visible").Default(true),
		field.Ints("nouns").Default([]int{}).Optional(),
		// 1: kindle
		// 2: 微信读书
		field.Int("source").Default(1),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			Immutable(),
		field.Time("deleted_at").
			Nillable().
			Optional(),
	}
}

func (Clipping) Indexes() []ent.Index {
	return []ent.Index{
		// unique index.
		index.Fields("dataId").
			StorageKey("clipping_data_iduq").
			Unique(),
	}
}

// Edges of the Clipping.
func (Clipping) Edges() []ent.Edge {
	return nil
}
