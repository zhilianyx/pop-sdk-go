package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsSkusGetResponse struct {
	pop.PopBaseResponse
	GoodsSkuGetResponse *PddGoodsSkusGetResponseGoodsSkuGetResponse `json:"goods_sku_get_response,omitempty"`
}

type PddGoodsSkusGetResponseGoodsSkuGetResponse struct {
	GoodsId *int64 `json:"goods_id,omitempty"`
	IsOnsale *int `json:"is_onsale,omitempty"`
	MultiPrice *int64 `json:"multi_price,omitempty"`
	OutSkuSn *string `json:"out_sku_sn,omitempty"`
	Quantity *int64 `json:"quantity,omitempty"`
	ReserveQuantity *int64 `json:"reserve_quantity,omitempty"`
	SinglePrice *int64 `json:"single_price,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	Spec []PddGoodsSkusGetResponseGoodsSkuGetResponseSpecItem `json:"spec,omitempty"`
}

type PddGoodsSkusGetResponseGoodsSkuGetResponseSpecItem struct {
	ParentSpecId *int64 `json:"parent_spec_id,omitempty"`
	ParentSpecName *string `json:"parent_spec_name,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
	SpecName *string `json:"spec_name,omitempty"`
	SpecNote *string `json:"spec_note,omitempty"`
}
