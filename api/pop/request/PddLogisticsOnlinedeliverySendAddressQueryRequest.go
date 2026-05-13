package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsOnlinedeliverySendAddressQueryRequest struct {
	pop.BaseRequest
}

func (r *PddLogisticsOnlinedeliverySendAddressQueryRequest) GetType() string { return "pdd.logistics.onlinedelivery.send.address.query" }

func (r *PddLogisticsOnlinedeliverySendAddressQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
