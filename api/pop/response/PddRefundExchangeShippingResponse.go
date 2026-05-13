package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddRefundExchangeShippingResponse struct {
	pop.PopBaseResponse
	Response *PddRefundExchangeShippingResponseResponse `json:"response,omitempty"`
}

type PddRefundExchangeShippingResponseResponse struct {
	Result *PddRefundExchangeShippingResponseResponseResult `json:"result,omitempty"`
}

type PddRefundExchangeShippingResponseResponseResult struct {
	AfterSalesId *int64 `json:"after_sales_id,omitempty"`
	Message *string `json:"message,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	Succ *bool `json:"succ,omitempty"`
}
