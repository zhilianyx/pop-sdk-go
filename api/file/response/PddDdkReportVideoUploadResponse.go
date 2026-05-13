package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkReportVideoUploadResponse struct {
	pop.PopBaseResponse
	Response *PddDdkReportVideoUploadResponseResponse `json:"response,omitempty"`
}

type PddDdkReportVideoUploadResponseResponse struct {
	Url *string `json:"url,omitempty"`
}
