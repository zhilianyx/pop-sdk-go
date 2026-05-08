package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsAddressGetRequest struct {
	pop.BaseRequest
}

func (r *PddLogisticsAddressGetRequest) GetType() string { return "pdd.logistics.address.get" }

func (r *PddLogisticsAddressGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
