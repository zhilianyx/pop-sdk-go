package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudGoodsListGetResponse struct {
	pop.PopBaseResponse
	GoodsListGetResponse *PddCloudGoodsListGetResponseGoodsListGetResponse `json:"goods_list_get_response,omitempty"`
}

type PddCloudGoodsListGetResponseGoodsListGetResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	GoodsList []PddCloudGoodsListGetResponseGoodsListGetResponseGoodsListItem `json:"goods_list,omitempty"`
	SubCode *int `json:"sub_code,omitempty"`
	SubMsg *string `json:"sub_msg,omitempty"`
	TotalCount *int `json:"total_count,omitempty"`
}

type PddCloudGoodsListGetResponseGoodsListGetResponseGoodsListItem struct {
	CreatedAt *int64 `json:"created_at,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsQuantity *int64 `json:"goods_quantity,omitempty"`
	GoodsReserveQuantity *int64 `json:"goods_reserve_quantity,omitempty"`
	ImageUrl *string `json:"image_url,omitempty"`
	IsMoreSku *int `json:"is_more_sku,omitempty"`
	IsOnsale *int `json:"is_onsale,omitempty"`
	SkuList []PddCloudGoodsListGetResponseGoodsListGetResponseGoodsListItemSkuListItem `json:"sku_list,omitempty"`
	ThumbUrl *string `json:"thumb_url,omitempty"`
}

type PddCloudGoodsListGetResponseGoodsListGetResponseGoodsListItemSkuListItem struct {
	IsSkuOnsale *int `json:"is_sku_onsale,omitempty"`
	OuterGoodsId *string `json:"outer_goods_id,omitempty"`
	OuterId *string `json:"outer_id,omitempty"`
	ReserveQuantity *int64 `json:"reserve_quantity,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	SkuQuantity *int64 `json:"sku_quantity,omitempty"`
	Spec *string `json:"spec,omitempty"`
	SpecDetails []PddCloudGoodsListGetResponseGoodsListGetResponseGoodsListItemSkuListItemSpecDetailsItem `json:"spec_details,omitempty"`
}

type PddCloudGoodsListGetResponseGoodsListGetResponseGoodsListItemSkuListItemSpecDetailsItem struct {
	ParentId *int64 `json:"parent_id,omitempty"`
	ParentName *string `json:"parent_name,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
	SpecName *string `json:"spec_name,omitempty"`
	SpecNote *string `json:"spec_note,omitempty"`
}
