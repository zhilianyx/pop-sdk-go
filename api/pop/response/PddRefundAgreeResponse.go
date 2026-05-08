package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddRefundAgreeResponse struct {
	pop.PopBaseResponse
	Response *PddRefundAgreeResponseResponse `json:"response,omitempty"`
}

type PddRefundAgreeResponseResponse struct {
	Result *PddRefundAgreeResponseResponseResult `json:"result,omitempty"`
}

type PddRefundAgreeResponseResponseResult struct {
	AfterSalesId *int64 `json:"after_sales_id,omitempty"`
	Message *string `json:"message,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	Succ *bool `json:"succ,omitempty"`
}
