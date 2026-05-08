package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsMaterialCreateResponse struct {
	pop.PopBaseResponse
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *int64 `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}
