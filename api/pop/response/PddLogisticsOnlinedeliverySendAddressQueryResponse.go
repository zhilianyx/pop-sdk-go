package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsOnlinedeliverySendAddressQueryResponse struct {
	pop.PopBaseResponse
	Response *PddLogisticsOnlinedeliverySendAddressQueryResponseResponse `json:"response,omitempty"`
}

type PddLogisticsOnlinedeliverySendAddressQueryResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddLogisticsOnlinedeliverySendAddressQueryResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddLogisticsOnlinedeliverySendAddressQueryResponseResponseResult struct {
	SendAddressInfoList []PddLogisticsOnlinedeliverySendAddressQueryResponseResponseResultSendAddressInfoListItem `json:"sendAddressInfoList,omitempty"`
}

type PddLogisticsOnlinedeliverySendAddressQueryResponseResponseResultSendAddressInfoListItem struct {
	AddressDetail *string `json:"addressDetail,omitempty"`
	AddressId *int64 `json:"addressId,omitempty"`
	CityCode *string `json:"cityCode,omitempty"`
	CityName *string `json:"cityName,omitempty"`
	ContactMobile *string `json:"contactMobile,omitempty"`
	ContactName *string `json:"contactName,omitempty"`
	DistrictCode *string `json:"districtCode,omitempty"`
	DistrictName *string `json:"districtName,omitempty"`
	ProvinceCode *string `json:"provinceCode,omitempty"`
	ProvinceName *string `json:"provinceName,omitempty"`
}
