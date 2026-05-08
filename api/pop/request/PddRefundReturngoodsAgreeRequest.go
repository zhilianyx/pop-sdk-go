package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddRefundReturngoodsAgreeRequest struct {
	pop.BaseRequest
	Request *PddRefundReturngoodsAgreeRequestRequest `json:"request,omitempty"`
}

func (r *PddRefundReturngoodsAgreeRequest) GetType() string { return "pdd.refund.returngoods.agree" }

func (r *PddRefundReturngoodsAgreeRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddRefundReturngoodsAgreeRequestRequest struct {
	AfterSalesId *int64 `json:"after_sales_id,omitempty"`
	OperateDesc *string `json:"operate_desc,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	ReturnAddressId *string `json:"return_address_id,omitempty"`
}
