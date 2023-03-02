package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// Book holds the schema definition for the Book entity.
type Book struct {
	ent.Schema
}

// Fields of the Book.
func (Book) Fields() []ent.Field {
	return []ent.Field{
		field.Float("rating").Default(0.0),
		field.String("author").Default(""),
		field.Time("pubdate").Default(time.Now),
		field.String("originTitle").Default("").StorageKey("origin_title"),
		field.String("image").Default(""),
		field.String("doubanId").Default("").StorageKey("douban_id"),
		field.String("title").Default(""),
		field.String("url").Default(""),
		field.Text("authorIntro").Default("").StorageKey("author_intro"),
		field.Text("summary").Default(""),
		field.Text("raw"),
	}
}

// Edges of the Book.
func (Book) Edges() []ent.Edge {
	return nil
}
