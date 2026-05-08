package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudRefundListIncrementGetRequest struct {
	pop.BaseRequest
	AfterSalesStatus *int `json:"after_sales_status,omitempty"`
	AfterSalesType *int `json:"after_sales_type,omitempty"`
	EndUpdatedAt *int64 `json:"end_updated_at,omitempty"`
	ExtendProps *string `json:"extend_props,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	StartUpdatedAt *int64 `json:"start_updated_at,omitempty"`
}

func (r *PddCloudRefundListIncrementGetRequest) GetType() string { return "pdd.cloud.refund.list.increment.get" }

func (r *PddCloudRefundListIncrementGetRequest) GetPlatform() int { return 1 }

func (r *PddCloudRefundListIncrementGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "after_sales_status", r.AfterSalesStatus)
	pop.SetParam(m, "after_sales_type", r.AfterSalesType)
	pop.SetParam(m, "end_updated_at", r.EndUpdatedAt)
	pop.SetParam(m, "extend_props", r.ExtendProps)
	pop.SetParam(m, "mall_id", r.MallId)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "start_updated_at", r.StartUpdatedAt)
	return m
}
