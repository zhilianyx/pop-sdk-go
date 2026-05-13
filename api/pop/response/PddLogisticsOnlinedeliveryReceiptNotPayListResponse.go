package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryReceiptNotPayListResponse struct {
	pop.PopBaseResponse
	Response *PddLogisticsOnlinedeliveryReceiptNotPayListResponseResponse `json:"response,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptNotPayListResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddLogisticsOnlinedeliveryReceiptNotPayListResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptNotPayListResponseResponseResult struct {
	NotPayDeliveryReceiptList []PddLogisticsOnlinedeliveryReceiptNotPayListResponseResponseResultNotPayDeliveryReceiptListItem `json:"notPayDeliveryReceiptList,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptNotPayListResponseResponseResultNotPayDeliveryReceiptListItem struct {
	Courier *PddLogisticsOnlinedeliveryReceiptNotPayListResponseResponseResultNotPayDeliveryReceiptListItemCourier `json:"courier,omitempty"`
	DeliveryReceiptSn *string `json:"deliveryReceiptSn,omitempty"`
	PackageHintCode *string `json:"packageHintCode,omitempty"`
	PredictPrice *int64 `json:"predictPrice,omitempty"`
	PredictWeight *int `json:"predictWeight,omitempty"`
	RealPrice *int64 `json:"realPrice,omitempty"`
	RealWeight *int `json:"realWeight,omitempty"`
	Receiver *PddLogisticsOnlinedeliveryReceiptNotPayListResponseResponseResultNotPayDeliveryReceiptListItemReceiver `json:"receiver,omitempty"`
	Sender *PddLogisticsOnlinedeliveryReceiptNotPayListResponseResponseResultNotPayDeliveryReceiptListItemSender `json:"sender,omitempty"`
	Status *int `json:"status,omitempty"`
	StatusDesc *string `json:"statusDesc,omitempty"`
	WaybillCode *string `json:"waybillCode,omitempty"`
	ShipCode *string `json:"shipCode,omitempty"`
	ShipName *string `json:"shipName,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptNotPayListResponseResponseResultNotPayDeliveryReceiptListItemCourier struct {
	CourierMobile *string `json:"courierMobile,omitempty"`
	CourierName *string `json:"courierName,omitempty"`
	ShipCode *string `json:"shipCode,omitempty"`
	ShipName *string `json:"shipName,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptNotPayListResponseResponseResultNotPayDeliveryReceiptListItemReceiver struct {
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

type PddLogisticsOnlinedeliveryReceiptNotPayListResponseResponseResultNotPayDeliveryReceiptListItemSender struct {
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
