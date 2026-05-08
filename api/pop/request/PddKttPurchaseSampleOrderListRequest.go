package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseSampleOrderListRequest struct {
	pop.BaseRequest
	Request *PddKttPurchaseSampleOrderListRequestRequest `json:"request,omitempty"`
}

func (r *PddKttPurchaseSampleOrderListRequest) GetType() string { return "pdd.ktt.purchase.sample.order.list" }

func (r *PddKttPurchaseSampleOrderListRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddKttPurchaseSampleOrderListRequestRequest struct {
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	CancelStatus *int `json:"cancel_status,omitempty"`
	EndUpdateTime *string `json:"end_update_time,omitempty"`
	PageNo *int `json:"page_no,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	ShippingStatus *int `json:"shipping_status,omitempty"`
	StartUpdatedTime *string `json:"start_updated_time,omitempty"`
}
