package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsMaterialDeleteResponse struct {
	pop.PopBaseResponse
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *int `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}
