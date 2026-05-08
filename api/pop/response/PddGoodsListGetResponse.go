package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsListGetResponse struct {
	pop.PopBaseResponse
	GoodsListGetResponse *PddGoodsListGetResponseGoodsListGetResponse `json:"goods_list_get_response,omitempty"`
}

type PddGoodsListGetResponseGoodsListGetResponse struct {
	GoodsList []PddGoodsListGetResponseGoodsListGetResponseGoodsListItem `json:"goods_list,omitempty"`
	TotalCount *int `json:"total_count,omitempty"`
}

type PddGoodsListGetResponseGoodsListGetResponseGoodsListItem struct {
	CreatedAt *int64 `json:"created_at,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsQuantity *int64 `json:"goods_quantity,omitempty"`
	GoodsReserveQuantity *int64 `json:"goods_reserve_quantity,omitempty"`
	ImageUrl *string `json:"image_url,omitempty"`
	IsMoreSku *int `json:"is_more_sku,omitempty"`
	IsOnsale *int `json:"is_onsale,omitempty"`
	SkuList []PddGoodsListGetResponseGoodsListGetResponseGoodsListItemSkuListItem `json:"sku_list,omitempty"`
	ThumbUrl *string `json:"thumb_url,omitempty"`
}

type PddGoodsListGetResponseGoodsListGetResponseGoodsListItemSkuListItem struct {
	IsSkuOnsale *int `json:"is_sku_onsale,omitempty"`
	OuterGoodsId *string `json:"outer_goods_id,omitempty"`
	OuterId *string `json:"outer_id,omitempty"`
	ReserveQuantity *int64 `json:"reserve_quantity,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	SkuQuantity *int64 `json:"sku_quantity,omitempty"`
	Spec *string `json:"spec,omitempty"`
	SpecDetails []PddGoodsListGetResponseGoodsListGetResponseGoodsListItemSkuListItemSpecDetailsItem `json:"spec_details,omitempty"`
}

type PddGoodsListGetResponseGoodsListGetResponseGoodsListItemSkuListItemSpecDetailsItem struct {
	ParentId *int64 `json:"parent_id,omitempty"`
	ParentName *string `json:"parent_name,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
	SpecName *string `json:"spec_name,omitempty"`
	SpecNote *string `json:"spec_note,omitempty"`
}
