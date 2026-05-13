package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddRefundReturngoodsAgreeResponse struct {
	pop.PopBaseResponse
	Response *PddRefundReturngoodsAgreeResponseResponse `json:"response,omitempty"`
}

type PddRefundReturngoodsAgreeResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddRefundReturngoodsAgreeResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddRefundReturngoodsAgreeResponseResponseResult struct {
	AfterSalesId *int64 `json:"after_sales_id,omitempty"`
	Message *string `json:"message,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	Success *bool `json:"success,omitempty"`
}
