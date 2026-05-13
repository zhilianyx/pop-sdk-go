package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkReportImgUploadResponse struct {
	pop.PopBaseResponse
	Response *PddDdkReportImgUploadResponseResponse `json:"response,omitempty"`
}

type PddDdkReportImgUploadResponseResponse struct {
	Url *string `json:"url,omitempty"`
}
