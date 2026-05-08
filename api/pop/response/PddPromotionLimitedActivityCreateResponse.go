package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPromotionLimitedActivityCreateResponse struct {
	pop.PopBaseResponse
	ResultList []PddPromotionLimitedActivityCreateResponseResultListItem `json:"result_list,omitempty"`
}

type PddPromotionLimitedActivityCreateResponseResultListItem struct {
	FailReason *string `json:"fail_reason,omitempty"`
	GoodsId *string `json:"goods_id,omitempty"`
	Status *int `json:"status,omitempty"`
}
