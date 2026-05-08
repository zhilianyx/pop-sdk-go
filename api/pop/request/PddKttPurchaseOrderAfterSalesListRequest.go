package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseOrderAfterSalesListRequest struct {
	pop.BaseRequest
	OpenAfterSalesStatus *int `json:"open_after_sales_status,omitempty"`
	PageNo *int `json:"page_no,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	ParentOrderSn *string `json:"parent_order_sn,omitempty"`
}

func (r *PddKttPurchaseOrderAfterSalesListRequest) GetType() string { return "pdd.ktt.purchase.order.after.sales.list" }

func (r *PddKttPurchaseOrderAfterSalesListRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "open_after_sales_status", r.OpenAfterSalesStatus)
	pop.SetParam(m, "page_no", r.PageNo)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "parent_order_sn", r.ParentOrderSn)
	return m
}
