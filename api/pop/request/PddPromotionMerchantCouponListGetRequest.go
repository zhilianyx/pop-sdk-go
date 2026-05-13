package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddPromotionMerchantCouponListGetRequest struct {
	pop.BaseRequest
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	BatchStartTimeFrom *int64 `json:"batch_start_time_from,omitempty"`
	BatchStartTimeTo *int64 `json:"batch_start_time_to,omitempty"`
	BatchStatus *int `json:"batch_status,omitempty"`
	SortBy *int `json:"sort_by,omitempty"`
}

func (r *PddPromotionMerchantCouponListGetRequest) GetType() string { return "pdd.promotion.merchant.coupon.list.get" }

func (r *PddPromotionMerchantCouponListGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "batch_start_time_from", r.BatchStartTimeFrom)
	pop.SetParam(m, "batch_start_time_to", r.BatchStartTimeTo)
	pop.SetParam(m, "batch_status", r.BatchStatus)
	pop.SetParam(m, "sort_by", r.SortBy)
	return m
}
