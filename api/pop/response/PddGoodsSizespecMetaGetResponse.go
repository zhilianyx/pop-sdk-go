package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsSizespecMetaGetResponse struct {
	pop.PopBaseResponse
	Response *PddGoodsSizespecMetaGetResponseResponse `json:"response,omitempty"`
}

type PddGoodsSizespecMetaGetResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddGoodsSizespecMetaGetResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddGoodsSizespecMetaGetResponseResponseResult struct {
	BatchableElementIds []*int `json:"batchable_element_ids,omitempty"`
	Elements []PddGoodsSizespecMetaGetResponseResponseResultElementsItem `json:"elements,omitempty"`
	Groups []PddGoodsSizespecMetaGetResponseResponseResultGroupsItem `json:"groups,omitempty"`
}

type PddGoodsSizespecMetaGetResponseResponseResultElementsItem struct {
	Id *int `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

type PddGoodsSizespecMetaGetResponseResponseResultGroupsItem struct {
	Id *int `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}
