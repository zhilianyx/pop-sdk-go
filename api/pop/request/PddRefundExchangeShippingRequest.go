package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddRefundExchangeShippingRequest struct {
	pop.BaseRequest
	Request *PddRefundExchangeShippingRequestRequest `json:"request,omitempty"`
}

func (r *PddRefundExchangeShippingRequest) GetType() string { return "pdd.refund.exchange.shipping" }

func (r *PddRefundExchangeShippingRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddRefundExchangeShippingRequestRequest struct {
	AfterSalesId *int64 `json:"after_sales_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	ShippingId *int `json:"shipping_id,omitempty"`
	ShippingName *string `json:"shipping_name,omitempty"`
	TrackingNumber *string `json:"tracking_number,omitempty"`
}
