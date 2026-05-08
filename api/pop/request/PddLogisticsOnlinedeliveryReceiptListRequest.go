package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryReceiptListRequest struct {
	pop.BaseRequest
	Request *PddLogisticsOnlinedeliveryReceiptListRequestRequest `json:"request,omitempty"`
}

func (r *PddLogisticsOnlinedeliveryReceiptListRequest) GetType() string { return "pdd.logistics.onlinedelivery.receipt.list" }

func (r *PddLogisticsOnlinedeliveryReceiptListRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddLogisticsOnlinedeliveryReceiptListRequestRequest struct {
	PageNo *int `json:"pageNo,omitempty"`
	PageSize *int `json:"pageSize,omitempty"`
	Status *int `json:"status,omitempty"`
}
