package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkReportVideoUploadPartResponse struct {
	pop.PopBaseResponse
	Response *PddDdkReportVideoUploadPartResponseResponse `json:"response,omitempty"`
}

type PddDdkReportVideoUploadPartResponseResponse struct {
	UploadedPartNum *int `json:"uploaded_part_num,omitempty"`
}
