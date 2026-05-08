package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryPredictPriceRequest struct {
	pop.BaseRequest
	Request *PddLogisticsOnlinedeliveryPredictPriceRequestRequest `json:"request,omitempty"`
}

func (r *PddLogisticsOnlinedeliveryPredictPriceRequest) GetType() string { return "pdd.logistics.onlinedelivery.predict.price" }

func (r *PddLogisticsOnlinedeliveryPredictPriceRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddLogisticsOnlinedeliveryPredictPriceRequestRequest struct {
	AddressId *int64 `json:"addressId,omitempty"`
	PredictOrders []PddLogisticsOnlinedeliveryPredictPriceRequestRequestPredictOrdersItem `json:"predictOrders,omitempty"`
	SendCityName *string `json:"sendCityName,omitempty"`
	SendDetail *string `json:"sendDetail,omitempty"`
	SendDistrictName *string `json:"sendDistrictName,omitempty"`
	SendProvinceName *string `json:"sendProvinceName,omitempty"`
	ShipCode *string `json:"shipCode,omitempty"`
}

type PddLogisticsOnlinedeliveryPredictPriceRequestRequestPredictOrdersItem struct {
	OrderSn *string `json:"orderSn,omitempty"`
	PredictWeight *int `json:"predictWeight,omitempty"`
}
