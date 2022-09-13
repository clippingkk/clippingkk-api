package model

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/clippingkk/clippingkk-api/ent/nfts"
)

type moralisApi struct {
	endpoint   string
	apiKey     string
	httpClient *http.Client
}

type MoralisApi interface {
	GetNFTs(ctx context.Context, chain nfts.Chain, tokenFormat MoralisAPIFormat, address string) (resp MoralisAPIGetNFTsResponse, err error)
}

type MoralisAPIFormat string

const (
	MoralisAPIFormatDecimal MoralisAPIFormat = "decimal"
	MoralisAPIFormatHex     MoralisAPIFormat = "hex"
)

// default endpoint: https://deep-index.moralis.io
func NewMoralisAPI(endpoint, apiKey string) MoralisApi {
	return moralisApi{
		endpoint:   endpoint,
		apiKey:     apiKey,
		httpClient: http.DefaultClient,
	}
}

func (m moralisApi) doRequest(req *http.Request, result interface{}) error {
	req.Header.Add("X-API-Key", m.apiKey)
	req.Header.Add("accept", "application/json")
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	return json.Unmarshal(body, result)
}

func (m moralisApi) GetNFTs(ctx context.Context, chain nfts.Chain, tokenFormat MoralisAPIFormat, address string) (resp MoralisAPIGetNFTsResponse, err error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf("%s/api/v2/%s/nft?chain=%s&format=%s", m.endpoint, address, chain.String(), tokenFormat),
		nil,
	)

	if err != nil {
		return
	}

	err = m.doRequest(req, &resp)
	if err != nil {
		return
	}
	return
}
