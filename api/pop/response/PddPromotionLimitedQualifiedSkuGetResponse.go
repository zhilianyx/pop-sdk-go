package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddPromotionLimitedQualifiedSkuGetResponse struct {
	pop.PopBaseResponse
	InValidSkuList []PddPromotionLimitedQualifiedSkuGetResponseInValidSkuListItem `json:"in_valid_sku_List,omitempty"`
	ValidSkuList []PddPromotionLimitedQualifiedSkuGetResponseValidSkuListItem `json:"valid_sku_list,omitempty"`
}

type PddPromotionLimitedQualifiedSkuGetResponseInValidSkuListItem struct {
	GoodsId *int64 `json:"goods_id,omitempty"`
	InvalidReason *string `json:"invalid_reason,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	ValidStatus *int `json:"valid_status,omitempty"`
}

type PddPromotionLimitedQualifiedSkuGetResponseValidSkuListItem struct {
	GoodsId *int64 `json:"goods_id,omitempty"`
	InvalidReason *string `json:"invalid_reason,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	ValidStatus *int `json:"valid_status,omitempty"`
}
