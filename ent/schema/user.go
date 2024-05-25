package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Annotations of the User.
func (User) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "users"},
	}
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
		field.String("email").Unique(),
		field.String("phone").Default(""),
		field.String("pwd"),
		field.String("avatar").Default(""),
		field.Bool("checked"),
		field.String("bio").Default(""),
		// unique by login
		field.String("domain").Default(""),

		field.String("stripe_customer_id").
			Default(""),
		field.Time("premium_end_at").
			Optional().
			Nillable(),

		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			Immutable(),
		field.Time("deletedAt").
			Optional().
			Nillable().
			StorageKey("deleted_at"),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("address", Web3Address.Type),
		edge.To("orders", Order.Type),
		edge.To("devices", Device.Type),
		edge.To("nouns", Noun.Type),
	}
}
