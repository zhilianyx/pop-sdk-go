package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryReceiptDetailRequest struct {
	pop.BaseRequest
	Request *PddLogisticsOnlinedeliveryReceiptDetailRequestRequest `json:"request,omitempty"`
}

func (r *PddLogisticsOnlinedeliveryReceiptDetailRequest) GetType() string { return "pdd.logistics.onlinedelivery.receipt.detail" }

func (r *PddLogisticsOnlinedeliveryReceiptDetailRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddLogisticsOnlinedeliveryReceiptDetailRequestRequest struct {
	DeliveryReceiptSn *string `json:"deliveryReceiptSn,omitempty"`
}
