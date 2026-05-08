package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryReceiptTriggerPayRequest struct {
	pop.BaseRequest
	Request *PddLogisticsOnlinedeliveryReceiptTriggerPayRequestRequest `json:"request,omitempty"`
}

func (r *PddLogisticsOnlinedeliveryReceiptTriggerPayRequest) GetType() string { return "pdd.logistics.onlinedelivery.receipt.trigger.pay" }

func (r *PddLogisticsOnlinedeliveryReceiptTriggerPayRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddLogisticsOnlinedeliveryReceiptTriggerPayRequestRequest struct {
	DeliveryReceiptSn *string `json:"deliveryReceiptSn,omitempty"`
}
