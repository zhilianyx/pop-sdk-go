package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkReportVideoUploadPartInitResponse struct {
	pop.PopBaseResponse
	Response *PddDdkReportVideoUploadPartInitResponseResponse `json:"response,omitempty"`
}

type PddDdkReportVideoUploadPartInitResponseResponse struct {
	UploadSign *string `json:"upload_sign,omitempty"`
}
