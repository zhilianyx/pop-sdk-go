package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttIncrementOrderQueryRequest struct {
	pop.BaseRequest
	ActivityNo *string `json:"activity_no,omitempty"`
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	CancelStatus *int `json:"cancel_status,omitempty"`
	EndUpdatedAt *int64 `json:"end_updated_at,omitempty"`
	PageNumber *int `json:"page_number,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	ShippingStatus *int `json:"shipping_status,omitempty"`
	StartUpdatedAt *int64 `json:"start_updated_at,omitempty"`
	VerificationStatus *int `json:"verification_status,omitempty"`
}

func (r *PddKttIncrementOrderQueryRequest) GetType() string { return "pdd.ktt.increment.order.query" }

func (r *PddKttIncrementOrderQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "activity_no", r.ActivityNo)
	pop.SetParam(m, "after_sales_status", r.AfterSalesStatus)
	pop.SetParam(m, "cancel_status", r.CancelStatus)
	pop.SetParam(m, "end_updated_at", r.EndUpdatedAt)
	pop.SetParam(m, "page_number", r.PageNumber)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "shipping_status", r.ShippingStatus)
	pop.SetParam(m, "start_updated_at", r.StartUpdatedAt)
	pop.SetParam(m, "verification_status", r.VerificationStatus)
	return m
}
