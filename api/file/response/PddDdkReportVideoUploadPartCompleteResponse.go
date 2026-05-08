package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkReportVideoUploadPartCompleteResponse struct {
	pop.PopBaseResponse
	Response *PddDdkReportVideoUploadPartCompleteResponseResponse `json:"response,omitempty"`
}

type PddDdkReportVideoUploadPartCompleteResponseResponse struct {
	Url *string `json:"url,omitempty"`
}
