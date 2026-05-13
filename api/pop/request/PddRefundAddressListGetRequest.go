package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddRefundAddressListGetRequest struct {
	pop.BaseRequest
}

func (r *PddRefundAddressListGetRequest) GetType() string { return "pdd.refund.address.list.get" }

func (r *PddRefundAddressListGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
