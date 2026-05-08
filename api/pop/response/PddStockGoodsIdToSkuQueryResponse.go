package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddStockGoodsIdToSkuQueryResponse struct {
	pop.PopBaseResponse
	OpenApiResponse *PddStockGoodsIdToSkuQueryResponseOpenApiResponse `json:"open_api_response,omitempty"`
}

type PddStockGoodsIdToSkuQueryResponseOpenApiResponse struct {
	Skus []PddStockGoodsIdToSkuQueryResponseOpenApiResponseSkusItem `json:"skus,omitempty"`
	Total *int `json:"total,omitempty"`
}

type PddStockGoodsIdToSkuQueryResponseOpenApiResponseSkusItem struct {
	ExistWare *bool `json:"exist_ware,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	IsOnsale *bool `json:"is_onsale,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	Specs []PddStockGoodsIdToSkuQueryResponseOpenApiResponseSkusItemSpecsItem `json:"specs,omitempty"`
	WareId *int64 `json:"ware_id,omitempty"`
}

type PddStockGoodsIdToSkuQueryResponseOpenApiResponseSkusItemSpecsItem struct {
	SpecId *int64 `json:"spec_id,omitempty"`
	SpecKey *string `json:"spec_key,omitempty"`
	SpecValue *string `json:"spec_value,omitempty"`
}
