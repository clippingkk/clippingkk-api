package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// ExternalAccount holds the schema definition for the ExternalAccount entity.
type ExternalAccount struct {
	ent.Schema
}

func (ExternalAccount) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "external_accounts"},
	}
}

func (ExternalAccount) Fields() []ent.Field {
	// var s string
	return []ent.Field{
		field.Int("userId").StorageKey("user_id").Unique(),
		field.String("wechatOpenId").Default("").StorageKey("wechat_openid"),
		field.String("wechatUnionId").Default("").StorageKey("wechat_unionid"),
		field.String("githubAccessToken").Default("").StorageKey("github_access_token"),
		field.String("appleUnique").Default(""),
		field.String("iosDeviceId").Default(""),
		// field.JSON("githubUser", &s).StorageKey("github_user"),
		// field.JSON("wechatUser", &s).StorageKey("wechat_user"),

		// field.Time("created_at").
		// 	Default(time.Now).
		// 	Immutable(),
		// field.Time("updated_at").
		// 	Default(time.Now).
		// 	UpdateDefault(time.Now).
		// 	Immutable(),
	}
}

// Edges of the ExternalAccount.
func (ExternalAccount) Edges() []ent.Edge {
	return nil
}
