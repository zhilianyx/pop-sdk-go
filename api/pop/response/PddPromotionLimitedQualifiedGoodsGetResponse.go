package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPromotionLimitedQualifiedGoodsGetResponse struct {
	pop.PopBaseResponse
	GoodsList []PddPromotionLimitedQualifiedGoodsGetResponseGoodsListItem `json:"goods_list,omitempty"`
	Total *int64 `json:"total,omitempty"`
}

type PddPromotionLimitedQualifiedGoodsGetResponseGoodsListItem struct {
	GoodsId *int64 `json:"goods_id,omitempty"`
}
