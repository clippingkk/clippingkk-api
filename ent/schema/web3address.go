package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
)

// Web3Address holds the schema definition for the Web3Address entity.
type Web3Address struct {
	ent.Schema
}

func (Web3Address) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.Time{},
	}
}

// Fields of the Web3Address.
func (Web3Address) Fields() []ent.Field {
	return []ent.Field{
		field.String("address").NotEmpty().Unique(),
	}
}

// Edges of the Web3Address.
func (Web3Address) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("owner", User.Type).
			Ref("address").
			Unique(),
	}
}
