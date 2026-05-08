package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryReceiptDetailResponse struct {
	pop.PopBaseResponse
	Response *PddLogisticsOnlinedeliveryReceiptDetailResponseResponse `json:"response,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptDetailResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddLogisticsOnlinedeliveryReceiptDetailResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptDetailResponseResponseResult struct {
	CancelFlag *bool `json:"cancelFlag,omitempty"`
	Courier *PddLogisticsOnlinedeliveryReceiptDetailResponseResponseResultCourier `json:"courier,omitempty"`
	DeliveryReceiptSn *string `json:"deliveryReceiptSn,omitempty"`
	OrderSn *string `json:"orderSn,omitempty"`
	PackageHintCode *string `json:"packageHintCode,omitempty"`
	PayFailReason *string `json:"payFailReason,omitempty"`
	PayStatus *int `json:"payStatus,omitempty"`
	PayStatusDesc *string `json:"payStatusDesc,omitempty"`
	PredictPrice *int64 `json:"predictPrice,omitempty"`
	PredictWeight *int `json:"predictWeight,omitempty"`
	PrintData *string `json:"printData,omitempty"`
	RealPrice *int64 `json:"realPrice,omitempty"`
	RealWeight *int `json:"realWeight,omitempty"`
	Receiver *PddLogisticsOnlinedeliveryReceiptDetailResponseResponseResultReceiver `json:"receiver,omitempty"`
	Sender *PddLogisticsOnlinedeliveryReceiptDetailResponseResponseResultSender `json:"sender,omitempty"`
	Status *int `json:"status,omitempty"`
	StatusDesc *string `json:"statusDesc,omitempty"`
	WaybillCode *string `json:"waybillCode,omitempty"`
	ShipCode *string `json:"shipCode,omitempty"`
	ShipName *string `json:"shipName,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptDetailResponseResponseResultCourier struct {
	CourierMobile *string `json:"courierMobile,omitempty"`
	CourierName *string `json:"courierName,omitempty"`
	ShipCode *string `json:"shipCode,omitempty"`
	ShipName *string `json:"shipName,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptDetailResponseResponseResultReceiver struct {
	AddressDetail *string `json:"addressDetail,omitempty"`
	CityCode *string `json:"cityCode,omitempty"`
	CityName *string `json:"cityName,omitempty"`
	ContactMobile *string `json:"contactMobile,omitempty"`
	ContactName *string `json:"contactName,omitempty"`
	DistrictCode *string `json:"districtCode,omitempty"`
	DistrictName *string `json:"districtName,omitempty"`
	ProvinceCode *string `json:"provinceCode,omitempty"`
	ProvinceName *string `json:"provinceName,omitempty"`
	TownCode *string `json:"townCode,omitempty"`
	TownName *string `json:"townName,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptDetailResponseResponseResultSender struct {
	AddressDetail *string `json:"addressDetail,omitempty"`
	CityCode *string `json:"cityCode,omitempty"`
	CityName *string `json:"cityName,omitempty"`
	ContactMobile *string `json:"contactMobile,omitempty"`
	ContactName *string `json:"contactName,omitempty"`
	DistrictCode *string `json:"districtCode,omitempty"`
	DistrictName *string `json:"districtName,omitempty"`
	ProvinceCode *string `json:"provinceCode,omitempty"`
	ProvinceName *string `json:"provinceName,omitempty"`
	TownCode *string `json:"townCode,omitempty"`
	TownName *string `json:"townName,omitempty"`
}
