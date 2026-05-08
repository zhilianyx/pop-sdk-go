package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseSampleOrderDeliveryRequest struct {
	pop.BaseRequest
	Request *PddKttPurchaseSampleOrderDeliveryRequestRequest `json:"request,omitempty"`
}

func (r *PddKttPurchaseSampleOrderDeliveryRequest) GetType() string { return "pdd.ktt.purchase.sample.order.delivery" }

func (r *PddKttPurchaseSampleOrderDeliveryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddKttPurchaseSampleOrderDeliveryRequestRequest struct {
	LogisticsId *int `json:"logistics_id,omitempty"`
	LogisticsName *string `json:"logistics_name,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	WaybillNo *string `json:"waybill_no,omitempty"`
}
