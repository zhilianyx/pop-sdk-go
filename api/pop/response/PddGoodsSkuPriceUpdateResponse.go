package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsSkuPriceUpdateResponse struct {
	pop.PopBaseResponse
	GoodsUpdateSkuPriceResponse *PddGoodsSkuPriceUpdateResponseGoodsUpdateSkuPriceResponse `json:"goods_update_sku_price_response,omitempty"`
}

type PddGoodsSkuPriceUpdateResponseGoodsUpdateSkuPriceResponse struct {
	GoodsCommitId *int64 `json:"goods_commit_id,omitempty"`
	IsSuccess *bool `json:"is_success,omitempty"`
}
