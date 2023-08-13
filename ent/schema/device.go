package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
)

// Device holds the schema definition for the Device entity.
type Device struct {
	ent.Schema
}

func (Device) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.Time{},
	}
}

// Fields of the Device.
func (Device) Fields() []ent.Field {
	return []ent.Field{
		field.String("deviceId"),
		field.String("deviceName"),
		field.String("appVersion"),
		field.String("iosDeviceToken"),
		field.Enum("os").Values("ios", "android", "web", "windows", "mac"),
		field.String("osVersion"),

		field.Int("userId").StorageKey("user_id"),
	}
}

// Edges of the Device.
func (Device) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("devices").
			Unique().
			Field("userId").
			Required(),
	}
}
