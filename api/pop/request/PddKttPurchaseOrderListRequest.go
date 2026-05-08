package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseOrderListRequest struct {
	pop.BaseRequest
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	CancelStatus *int `json:"cancel_status,omitempty"`
	EndUpdatedTime *int64 `json:"end_updated_time,omitempty"`
	PageNo *int `json:"page_no,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	ShippingStatus *int `json:"shipping_status,omitempty"`
	StartUpdateTime *int64 `json:"start_update_time,omitempty"`
}

func (r *PddKttPurchaseOrderListRequest) GetType() string { return "pdd.ktt.purchase.order.list" }

func (r *PddKttPurchaseOrderListRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "after_sales_status", r.AfterSalesStatus)
	pop.SetParam(m, "cancel_status", r.CancelStatus)
	pop.SetParam(m, "end_updated_time", r.EndUpdatedTime)
	pop.SetParam(m, "page_no", r.PageNo)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "shipping_status", r.ShippingStatus)
	pop.SetParam(m, "start_update_time", r.StartUpdateTime)
	return m
}
