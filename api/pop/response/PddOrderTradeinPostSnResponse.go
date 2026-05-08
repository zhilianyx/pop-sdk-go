package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderTradeinPostSnResponse struct {
	pop.PopBaseResponse
	Response *PddOrderTradeinPostSnResponseResponse `json:"response,omitempty"`
}

type PddOrderTradeinPostSnResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Success *bool `json:"success,omitempty"`
}
