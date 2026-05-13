package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsContactNumberQueryResponse struct {
	pop.PopBaseResponse
	IdentifyNumber *string `json:"identify_number,omitempty"`
	MaskedRealNumber *string `json:"masked_real_number,omitempty"`
	RealNumber *string `json:"real_number,omitempty"`
	Result *int `json:"result,omitempty"`
	VirtualNumber *string `json:"virtual_number,omitempty"`
}
