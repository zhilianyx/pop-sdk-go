package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryCourierQueryRequest struct {
	pop.BaseRequest
	Request *PddLogisticsOnlinedeliveryCourierQueryRequestRequest `json:"request,omitempty"`
}

func (r *PddLogisticsOnlinedeliveryCourierQueryRequest) GetType() string { return "pdd.logistics.onlinedelivery.courier.query" }

func (r *PddLogisticsOnlinedeliveryCourierQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddLogisticsOnlinedeliveryCourierQueryRequestRequest struct {
	AddressId *int64 `json:"addressId,omitempty"`
	SendCityName *string `json:"sendCityName,omitempty"`
	SendDetail *string `json:"sendDetail,omitempty"`
	SendDistrictName *string `json:"sendDistrictName,omitempty"`
	SendProvinceName *string `json:"sendProvinceName,omitempty"`
}
