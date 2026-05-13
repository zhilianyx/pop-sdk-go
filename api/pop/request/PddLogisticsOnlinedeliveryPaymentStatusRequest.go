package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryPaymentStatusRequest struct {
	pop.BaseRequest
}

func (r *PddLogisticsOnlinedeliveryPaymentStatusRequest) GetType() string { return "pdd.logistics.onlinedelivery.payment.status" }

func (r *PddLogisticsOnlinedeliveryPaymentStatusRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
