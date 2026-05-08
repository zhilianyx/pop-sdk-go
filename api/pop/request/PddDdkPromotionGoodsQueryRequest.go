package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkPromotionGoodsQueryRequest struct {
	pop.BaseRequest
	GoodsId *int64 `json:"goods_id,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	PageNumber *int `json:"page_number,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	StatusList []*int `json:"status_list,omitempty"`
	UpdateEndTime *int64 `json:"update_end_time,omitempty"`
	UpdateStartTime *int64 `json:"update_start_time,omitempty"`
}

func (r *PddDdkPromotionGoodsQueryRequest) GetType() string { return "pdd.ddk.promotion.goods.query" }

func (r *PddDdkPromotionGoodsQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "mall_id", r.MallId)
	pop.SetParam(m, "page_number", r.PageNumber)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "status_list", r.StatusList)
	pop.SetParam(m, "update_end_time", r.UpdateEndTime)
	pop.SetParam(m, "update_start_time", r.UpdateStartTime)
	return m
}
