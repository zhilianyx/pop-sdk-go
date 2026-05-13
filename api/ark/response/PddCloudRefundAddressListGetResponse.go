package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudRefundAddressListGetResponse struct {
	pop.PopBaseResponse
	RefundAddressListGetResponse *PddCloudRefundAddressListGetResponseRefundAddressListGetResponse `json:"refund_address_list_get_response,omitempty"`
}

type PddCloudRefundAddressListGetResponseRefundAddressListGetResponse struct {
	RefundAddressList []PddCloudRefundAddressListGetResponseRefundAddressListGetResponseRefundAddressListItem `json:"refund_address_list,omitempty"`
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	SubCode *int `json:"sub_code,omitempty"`
	SubMsg *string `json:"sub_msg,omitempty"`
}

type PddCloudRefundAddressListGetResponseRefundAddressListGetResponseRefundAddressListItem struct {
	CityId *int `json:"city_id,omitempty"`
	CityName *string `json:"city_name,omitempty"`
	DistrictId *int `json:"district_id,omitempty"`
	DistrictName *string `json:"district_name,omitempty"`
	Id *int64 `json:"id,omitempty"`
	IsDefault *string `json:"is_default,omitempty"`
	IsLegal *bool `json:"is_legal,omitempty"`
	IsValidated *bool `json:"is_validated,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	ProvinceId *int `json:"province_id,omitempty"`
	ProvinceName *string `json:"province_name,omitempty"`
	RefundAddress *string `json:"refund_address,omitempty"`
	RefundAddressId *string `json:"refund_address_id,omitempty"`
	RefundName *string `json:"refund_name,omitempty"`
	RefundPhone *string `json:"refund_phone,omitempty"`
	RefundTel *string `json:"refund_tel,omitempty"`
}
