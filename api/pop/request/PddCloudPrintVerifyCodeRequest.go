package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudPrintVerifyCodeRequest struct {
	pop.BaseRequest
	CloudPrintVerifyCodeRequest *PddCloudPrintVerifyCodeRequestCloudPrintVerifyCodeRequest `json:"cloud_print_verify_code_request,omitempty"`
}

func (r *PddCloudPrintVerifyCodeRequest) GetType() string { return "pdd.cloud.print.verify.code" }

func (r *PddCloudPrintVerifyCodeRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cloud_print_verify_code_request", r.CloudPrintVerifyCodeRequest)
	return m
}

type PddCloudPrintVerifyCodeRequestCloudPrintVerifyCodeRequest struct {
	PrinterId *string `json:"printer_id,omitempty"`
}
