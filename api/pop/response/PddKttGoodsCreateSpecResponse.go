package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttGoodsCreateSpecResponse struct {
	pop.PopBaseResponse
	Response *PddKttGoodsCreateSpecResponseResponse `json:"response,omitempty"`
}

type PddKttGoodsCreateSpecResponseResponse struct {
	Success *bool `json:"success,omitempty"`
}

type PddKttGoodsCreateSpecResponseResponseSpecMapValueItem struct {
	Name *string `json:"name,omitempty"`
	ParentName *string `json:"parent_name,omitempty"`
	SpecId *int64 `json:"spec_id,omitempty"`
}
