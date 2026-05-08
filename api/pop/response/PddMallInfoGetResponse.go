package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddMallInfoGetResponse struct {
	pop.PopBaseResponse
	MallInfoGetResponse *PddMallInfoGetResponseMallInfoGetResponse `json:"mall_info_get_response,omitempty"`
}

type PddMallInfoGetResponseMallInfoGetResponse struct {
	Logo *string `json:"logo,omitempty"`
	MallDesc *string `json:"mall_desc,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	MallName *string `json:"mall_name,omitempty"`
	MerchantType *int `json:"merchant_type,omitempty"`
	MallCharacter *int `json:"mall_character,omitempty"`
}
