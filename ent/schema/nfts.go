package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"
)

type MoralisNftItem struct {
	TokenAddress      string `json:"token_address"`
	TokenID           string `json:"token_id"`
	OwnerOf           string `json:"owner_of"`
	BlockNumber       string `json:"block_number"`
	BlockNumberMinted string `json:"block_number_minted"`
	TokenHash         string `json:"token_hash"`
	Amount            string `json:"amount"`
	ContractType      string `json:"contract_type"`
	Name              string `json:"name"`
	Symbol            string `json:"symbol"`
	TokenURI          string `json:"token_uri"`
	// JSON inside
	Metadata         string `json:"metadata"`
	LastTokenURISync string `json:"last_token_uri_sync"`
	LastMetadataSync string `json:"last_metadata_sync"`
}

// WebHook holds the schema definition for the WebHook entity.
type Nfts struct {
	ent.Schema
}

// Fields of the WebHook.
func (Nfts) Fields() []ent.Field {
	return []ent.Field{
		field.String("address"),
		field.Int("owner"),
		field.Enum("chain").Values("eth", "polygon"),
		field.JSON("nfts", &[]MoralisNftItem{}),
	}
}

func (Nfts) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.Time{},
	}
}

func (Nfts) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("address", "chain").Unique(),
	}
}

// Edges of the WebHook.
func (Nfts) Edges() []ent.Edge {
	return nil
}
