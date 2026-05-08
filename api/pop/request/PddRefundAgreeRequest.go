package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddRefundAgreeRequest struct {
	pop.BaseRequest
	Request *PddRefundAgreeRequestRequest `json:"request,omitempty"`
}

func (r *PddRefundAgreeRequest) GetType() string { return "pdd.refund.agree" }

func (r *PddRefundAgreeRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddRefundAgreeRequestRequest struct {
	AfterSalesId *int64 `json:"after_sales_id,omitempty"`
	OperateDesc *string `json:"operate_desc,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}
