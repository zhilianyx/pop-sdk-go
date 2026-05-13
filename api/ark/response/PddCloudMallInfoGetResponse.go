package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudMallInfoGetResponse struct {
	pop.PopBaseResponse
	MallInfoGetResponse *PddCloudMallInfoGetResponseMallInfoGetResponse `json:"mall_info_get_response,omitempty"`
}

type PddCloudMallInfoGetResponseMallInfoGetResponse struct {
	Logo *string `json:"logo,omitempty"`
	MallCharacter *int `json:"mall_character,omitempty"`
	MallDesc *string `json:"mall_desc,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	MallName *string `json:"mall_name,omitempty"`
	MerchantType *int `json:"merchant_type,omitempty"`
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	SubCode *int `json:"sub_code,omitempty"`
	SubMsg *string `json:"sub_msg,omitempty"`
}
