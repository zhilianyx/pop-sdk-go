package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsSizespecClassGetResponse struct {
	pop.PopBaseResponse
	Response *PddGoodsSizespecClassGetResponseResponse `json:"response,omitempty"`
}

type PddGoodsSizespecClassGetResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result []PddGoodsSizespecClassGetResponseResponseResultItem `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddGoodsSizespecClassGetResponseResponseResultItem struct {
	Children []PddGoodsSizespecClassGetResponseResponseResultItemChildrenItem `json:"children,omitempty"`
	Id *int `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

type PddGoodsSizespecClassGetResponseResponseResultItemChildrenItem struct {
	Id *int `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}
