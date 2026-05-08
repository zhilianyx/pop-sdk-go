package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttOrderVoucherSyncResponse struct {
	pop.PopBaseResponse
	Response *PddKttOrderVoucherSyncResponseResponse `json:"response,omitempty"`
}

type PddKttOrderVoucherSyncResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKttOrderVoucherSyncResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKttOrderVoucherSyncResponseResponseResult struct {
	CreatedNumber *int `json:"created_number,omitempty"`
	UpdatedNumber *int `json:"updated_number,omitempty"`
}
