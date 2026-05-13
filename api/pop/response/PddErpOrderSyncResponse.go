package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddErpOrderSyncResponse struct {
	pop.PopBaseResponse
	ErrorCode *int64 `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *bool `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}
