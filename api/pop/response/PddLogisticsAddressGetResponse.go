package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsAddressGetResponse struct {
	pop.PopBaseResponse
	LogisticsAddressGetResponse *PddLogisticsAddressGetResponseLogisticsAddressGetResponse `json:"logistics_address_get_response,omitempty"`
}

type PddLogisticsAddressGetResponseLogisticsAddressGetResponse struct {
	LogisticsAddressList []PddLogisticsAddressGetResponseLogisticsAddressGetResponseLogisticsAddressListItem `json:"logistics_address_list,omitempty"`
}

type PddLogisticsAddressGetResponseLogisticsAddressGetResponseLogisticsAddressListItem struct {
	Id *int64 `json:"id,omitempty"`
	IsEnabled *int `json:"is_enabled,omitempty"`
	NationalCode *string `json:"national_code,omitempty"`
	ParentId *int64 `json:"parent_id,omitempty"`
	RegionName *string `json:"region_name,omitempty"`
	RegionType *int `json:"region_type,omitempty"`
}
