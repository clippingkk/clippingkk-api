package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"
)

// UserConnects holds the schema definition for the UserConnects entity.
type UserConnects struct {
	ent.Schema
}

func (UserConnects) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.Time{},
	}
}

// Fields of the UserConnects.
func (UserConnects) Fields() []ent.Field {
	return []ent.Field{
		// 谁发起的
		field.Int("owner"),
		// 谁是被关注的
		field.Int("target"),
		// 0 = follow
		field.Int("connect_type").Default(0),
		field.String("reason").Default("user will"),
	}
}

func (UserConnects) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("owner", "target", "connect_type").Unique(),
	}
}

// Edges of the UserConnects.
func (UserConnects) Edges() []ent.Edge {
	return nil
}
