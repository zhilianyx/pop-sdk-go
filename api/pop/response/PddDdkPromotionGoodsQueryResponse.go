package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkPromotionGoodsQueryResponse struct {
	pop.PopBaseResponse
	Response *PddDdkPromotionGoodsQueryResponseResponse `json:"response,omitempty"`
}

type PddDdkPromotionGoodsQueryResponseResponse struct {
	ApplicationList []PddDdkPromotionGoodsQueryResponseResponseApplicationListItem `json:"application_list,omitempty"`
	Total *int `json:"total,omitempty"`
}

type PddDdkPromotionGoodsQueryResponseResponseApplicationListItem struct {
	Comment *string `json:"comment,omitempty"`
	CommitTime *int64 `json:"commit_time,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	PromotionEndTime *int64 `json:"promotion_end_time,omitempty"`
	PromotionStartTime *int64 `json:"promotion_start_time,omitempty"`
	Status *int `json:"status,omitempty"`
	UpdatedAt *int64 `json:"updated_at,omitempty"`
}
