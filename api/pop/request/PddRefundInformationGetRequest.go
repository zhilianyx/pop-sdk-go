package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddRefundInformationGetRequest struct {
	pop.BaseRequest
	AfterSalesId *int64 `json:"after_sales_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}

func (r *PddRefundInformationGetRequest) GetType() string { return "pdd.refund.information.get" }

func (r *PddRefundInformationGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "after_sales_id", r.AfterSalesId)
	pop.SetParam(m, "order_sn", r.OrderSn)
	return m
}
