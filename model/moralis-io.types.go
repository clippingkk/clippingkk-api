package model

import "github.com/clippingkk/clippingkk-api/ent/schema"

type MoralisAPIGetNFTsResponse struct {
	Total    int                     `json:"total"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
	Cursor   interface{}             `json:"cursor"`
	Result   []schema.MoralisNftItem `json:"result"`
	Status   string                  `json:"status"`
}
