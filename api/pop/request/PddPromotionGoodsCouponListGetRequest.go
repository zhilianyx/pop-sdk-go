package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPromotionGoodsCouponListGetRequest struct {
	pop.BaseRequest
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	QueryRange *int `json:"query_range,omitempty"`
	BatchStatus *int `json:"batch_status,omitempty"`
	SortBy *int `json:"sort_by,omitempty"`
}

func (r *PddPromotionGoodsCouponListGetRequest) GetType() string { return "pdd.promotion.goods.coupon.list.get" }

func (r *PddPromotionGoodsCouponListGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "query_range", r.QueryRange)
	pop.SetParam(m, "batch_status", r.BatchStatus)
	pop.SetParam(m, "sort_by", r.SortBy)
	return m
}
