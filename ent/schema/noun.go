package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
)

// Noun holds the schema definition for the Noun entity.
type Noun struct {
	ent.Schema
}

func (Noun) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.Time{},
	}
}

// Fields of the Noun.
func (Noun) Fields() []ent.Field {
	return []ent.Field{
		field.String("noun").NotEmpty().MaxLen(64).MinLen(1),
		// 书 id, 这里是 douban book id, 是否作用于某个书
		field.String("book_id").Default(""),
		// clipping id， 是否仅作用与某个特殊 clipping
		field.Int("clipping_id").Default(-1),
		// markdown content
		field.Text("content").Default(""),
		// 更新的人
		field.Ints("updaters").Default([]int{}),
		// 0: 所有
		// 1: 仅限此书
		// 2: 仅限此 clipping
		// 3: 强制屏蔽, operate can only made by admin
		// 3 > 2 > 1 > 0
		field.Int("scope").Default(0),
	}
}

// Edges of the Noun.
func (Noun) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("creator", User.Type).
			Ref("nouns").
			Unique().
			Required(),
	}
}
