package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkReportVideoUploadPartInitRequest struct {
	pop.BaseRequest
	ContentType *string `json:"content_type,omitempty"`
}

func (r *PddDdkReportVideoUploadPartInitRequest) GetType() string { return "pdd.ddk.report.video.upload.part.init" }

func (r *PddDdkReportVideoUploadPartInitRequest) GetPlatform() int { return 2 }

func (r *PddDdkReportVideoUploadPartInitRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "content_type", r.ContentType)
	return m
}
