package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkReportVideoUploadPartCompleteRequest struct {
	pop.BaseRequest
	UploadSign *string `json:"upload_sign,omitempty"`
}

func (r *PddDdkReportVideoUploadPartCompleteRequest) GetType() string { return "pdd.ddk.report.video.upload.part.complete" }

func (r *PddDdkReportVideoUploadPartCompleteRequest) GetPlatform() int { return 2 }

func (r *PddDdkReportVideoUploadPartCompleteRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "upload_sign", r.UploadSign)
	return m
}
