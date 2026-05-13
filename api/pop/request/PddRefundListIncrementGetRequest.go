package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddRefundListIncrementGetRequest struct {
	pop.BaseRequest
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	AfterSalesType *int `json:"after_sales_type,omitempty"`
	EndUpdatedAt *int64 `json:"end_updated_at,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	StartUpdatedAt *int64 `json:"start_updated_at,omitempty"`
}

func (r *PddRefundListIncrementGetRequest) GetType() string { return "pdd.refund.list.increment.get" }

func (r *PddRefundListIncrementGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "after_sales_status", r.AfterSalesStatus)
	pop.SetParam(m, "after_sales_type", r.AfterSalesType)
	pop.SetParam(m, "end_updated_at", r.EndUpdatedAt)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "start_updated_at", r.StartUpdatedAt)
	return m
}
