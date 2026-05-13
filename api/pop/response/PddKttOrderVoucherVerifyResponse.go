package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttOrderVoucherVerifyResponse struct {
	pop.PopBaseResponse
	Response *PddKttOrderVoucherVerifyResponseResponse `json:"response,omitempty"`
}

type PddKttOrderVoucherVerifyResponseResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddKttOrderVoucherVerifyResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddKttOrderVoucherVerifyResponseResponseResult struct {
	RefundTimes *int `json:"refund_times,omitempty"`
	TotalVerificationTimes *int `json:"total_verification_times,omitempty"`
	VerifiedTimes *int `json:"verified_times,omitempty"`
}
