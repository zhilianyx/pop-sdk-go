package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryReceiptCancelRequest struct {
	pop.BaseRequest
	Request *PddLogisticsOnlinedeliveryReceiptCancelRequestRequest `json:"request,omitempty"`
}

func (r *PddLogisticsOnlinedeliveryReceiptCancelRequest) GetType() string { return "pdd.logistics.onlinedelivery.receipt.cancel" }

func (r *PddLogisticsOnlinedeliveryReceiptCancelRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddLogisticsOnlinedeliveryReceiptCancelRequestRequest struct {
	CancelType *int `json:"cancelType,omitempty"`
	DeliveryReceiptSn *string `json:"deliveryReceiptSn,omitempty"`
}
