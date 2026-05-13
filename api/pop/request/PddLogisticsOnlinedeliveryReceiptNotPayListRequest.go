package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryReceiptNotPayListRequest struct {
	pop.BaseRequest
}

func (r *PddLogisticsOnlinedeliveryReceiptNotPayListRequest) GetType() string { return "pdd.logistics.onlinedelivery.receipt.not.pay.list" }

func (r *PddLogisticsOnlinedeliveryReceiptNotPayListRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
