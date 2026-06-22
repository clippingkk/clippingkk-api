package schema

import (
	"context"
	"net/http"

	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/ent/nfts"
	"github.com/clippingkk/clippingkk-api/ent/schema"
	"github.com/clippingkk/clippingkk-api/ent/user"
	"github.com/clippingkk/clippingkk-api/ent/web3address"
	"github.com/clippingkk/clippingkk-api/model"
)

type nftListResponse struct {
	userId int
	items  []schema.MoralisNftItem
}

func (u userResponse) Nfts(ctx context.Context) (result nftListResponse, err error) {
	result.userId = u.requestUserID

	tx, err := model.EntClient.Tx(ctx)
	if err != nil {
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	nftsResult, err := tx.Nfts.Query().Where(nfts.Owner(u.requestUserID)).All(ctx)
	if err == nil && len(nftsResult) > 0 {
		for _, x := range nftsResult {
			if x == nil || x.Nfts == nil {
				continue
			}
			result.items = append(result.items, *x.Nfts...)
		}
		if err = tx.Commit(); err != nil {
			tx.Rollback()
			err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		}
		return
	}
	if err != nil && !ent.IsNotFound(err) {
		tx.Rollback()
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}
	err = nil

	web3addr, err := tx.Web3Address.Query().Where(web3address.HasOwnerWith(user.ID(u.requestUserID))).Only(ctx)
	if err != nil {
		tx.Rollback()
		if !ent.IsNotFound(err) {
			err = NewGraphQLHttpError(http.StatusInternalServerError, err)
			return
		}
		err = nil
		return
	}

	// load from api
	resp, err := moralisService.GetNFTs(ctx, nfts.ChainEth, model.MoralisAPIFormatDecimal, web3addr.Address)
	if err != nil {
		tx.Rollback()
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}
	respPolygon, err := moralisService.GetNFTs(ctx, nfts.ChainPolygon, model.MoralisAPIFormatDecimal, web3addr.Address)
	if err != nil {
		tx.Rollback()
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	// set to data
	nn, err := tx.
		Nfts.
		Create().
		SetAddress(web3addr.Address).
		SetChain(nfts.ChainEth).
		SetOwner(u.requestUserID).
		SetNfts(&resp.Result).
		Save(ctx)
	if err != nil {
		tx.Rollback()
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	nn2, err := tx.
		Nfts.
		Create().
		SetAddress(web3addr.Address).
		SetChain(nfts.ChainPolygon).
		SetOwner(u.requestUserID).
		SetNfts(&respPolygon.Result).
		Save(ctx)

	if err != nil {
		tx.Rollback()
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}
	if err = tx.Commit(); err != nil {
		tx.Rollback()
		err = NewGraphQLHttpError(http.StatusInternalServerError, err)
		return
	}

	result.items = append(result.items, *nn.Nfts...)
	result.items = append(result.items, *nn2.Nfts...)
	return
}

func (n nftListResponse) Count() int32 {
	return int32(len(n.items))
}

func (n nftListResponse) Edges() (result []nftItemResponse) {
	for _, x := range n.items {
		result = append(result, nftItemResponse{
			item: x,
		})
	}

	return
}

type nftItemResponse struct {
	item schema.MoralisNftItem
}

func (n nftItemResponse) TokenAddress() string {
	return n.item.TokenAddress
}
func (n nftItemResponse) TokenID() string {
	return n.item.TokenID
}
func (n nftItemResponse) OwnerOf() string {
	return n.item.OwnerOf
}
func (n nftItemResponse) BlockNumber() string {
	return n.item.BlockNumber
}
func (n nftItemResponse) BlockNumberMinted() string {
	return n.item.BlockNumberMinted
}
func (n nftItemResponse) TokenHash() string {
	return n.item.TokenHash
}
func (n nftItemResponse) Amount() string {
	return n.item.Amount
}
func (n nftItemResponse) ContractType() string {
	return n.item.ContractType
}
func (n nftItemResponse) Name() string {
	return n.item.Name
}
func (n nftItemResponse) Symbol() string {
	return n.item.Symbol
}
func (n nftItemResponse) TokenURI() string {
	return n.item.TokenURI
}
func (n nftItemResponse) Metadata() string {
	return n.item.Metadata
}
func (n nftItemResponse) LastTokenURISync() string {
	return n.item.LastTokenURISync
}
func (n nftItemResponse) LastMetadataSync() string {
	return n.item.LastMetadataSync
}
