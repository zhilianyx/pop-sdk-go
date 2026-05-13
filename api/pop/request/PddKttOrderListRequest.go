package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttOrderListRequest struct {
	pop.BaseRequest
	ActivityNo *string `json:"activity_no,omitempty"`
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	CancelStatus *int `json:"cancel_status,omitempty"`
	ConfirmAtBegin *int64 `json:"confirm_at_begin,omitempty"`
	ConfirmAtEnd *int64 `json:"confirm_at_end,omitempty"`
	PageNumber *int `json:"page_number,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	ShippingStatus *int `json:"shipping_status,omitempty"`
	VerificationStatus *int `json:"verification_status,omitempty"`
}

func (r *PddKttOrderListRequest) GetType() string { return "pdd.ktt.order.list" }

func (r *PddKttOrderListRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "activity_no", r.ActivityNo)
	pop.SetParam(m, "after_sales_status", r.AfterSalesStatus)
	pop.SetParam(m, "cancel_status", r.CancelStatus)
	pop.SetParam(m, "confirm_at_begin", r.ConfirmAtBegin)
	pop.SetParam(m, "confirm_at_end", r.ConfirmAtEnd)
	pop.SetParam(m, "page_number", r.PageNumber)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "shipping_status", r.ShippingStatus)
	pop.SetParam(m, "verification_status", r.VerificationStatus)
	return m
}
