package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudPrintVerifyCodeResponse struct {
	pop.PopBaseResponse
	CloudPrintVerifyCodeResponse *PddCloudPrintVerifyCodeResponseCloudPrintVerifyCodeResponse `json:"cloud_print_verify_code_response,omitempty"`
}

type PddCloudPrintVerifyCodeResponseCloudPrintVerifyCodeResponse struct {
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	Result *PddCloudPrintVerifyCodeResponseCloudPrintVerifyCodeResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddCloudPrintVerifyCodeResponseCloudPrintVerifyCodeResponseResult struct {
	Result *bool `json:"result,omitempty"`
}
