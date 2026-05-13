package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddPromotionLimitedActivityCancelRequest struct {
	pop.BaseRequest
	DetailId *int64 `json:"detail_id,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
}

func (r *PddPromotionLimitedActivityCancelRequest) GetType() string { return "pdd.promotion.limited.activity.cancel" }

func (r *PddPromotionLimitedActivityCancelRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "detail_id", r.DetailId)
	pop.SetParam(m, "goods_id", r.GoodsId)
	return m
}
