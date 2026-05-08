package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOpenVirtualNumberCheckResponse struct {
	pop.PopBaseResponse
	OpenVirtualNumberCheckResponse *PddOpenVirtualNumberCheckResponseOpenVirtualNumberCheckResponse `json:"open_virtual_number_check_response,omitempty"`
}

type PddOpenVirtualNumberCheckResponseOpenVirtualNumberCheckResponse struct {
	Result *PddOpenVirtualNumberCheckResponseOpenVirtualNumberCheckResponseResult `json:"result,omitempty"`
}

type PddOpenVirtualNumberCheckResponseOpenVirtualNumberCheckResponseResult struct {
	BindTimestamp *int64 `json:"bind_timestamp,omitempty"`
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Match *bool `json:"match,omitempty"`
	Virtual *bool `json:"virtual,omitempty"`
}
