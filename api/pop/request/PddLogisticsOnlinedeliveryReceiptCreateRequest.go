package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryReceiptCreateRequest struct {
	pop.BaseRequest
	Request *PddLogisticsOnlinedeliveryReceiptCreateRequestRequest `json:"request,omitempty"`
}

func (r *PddLogisticsOnlinedeliveryReceiptCreateRequest) GetType() string { return "pdd.logistics.onlinedelivery.receipt.create" }

func (r *PddLogisticsOnlinedeliveryReceiptCreateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddLogisticsOnlinedeliveryReceiptCreateRequestRequest struct {
	AddressId *int64 `json:"addressId,omitempty"`
	ContactMobile *string `json:"contactMobile,omitempty"`
	ContactName *string `json:"contactName,omitempty"`
	Orders []PddLogisticsOnlinedeliveryReceiptCreateRequestRequestOrdersItem `json:"orders,omitempty"`
	SendCityName *string `json:"sendCityName,omitempty"`
	SendDetail *string `json:"sendDetail,omitempty"`
	SendDistrictName *string `json:"sendDistrictName,omitempty"`
	SendProvinceName *string `json:"sendProvinceName,omitempty"`
	ShipCode *string `json:"shipCode,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptCreateRequestRequestOrdersItem struct {
	OrderSn *string `json:"orderSn,omitempty"`
	PredictWeight *int `json:"predictWeight,omitempty"`
}
