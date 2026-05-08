package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkReportVideoUploadRequest struct {
	pop.BaseRequest
	File *pop.FileItem `json:"file,omitempty"`
}

func (r *PddDdkReportVideoUploadRequest) GetType() string { return "pdd.ddk.report.video.upload" }

func (r *PddDdkReportVideoUploadRequest) GetPlatform() int { return 2 }

func (r *PddDdkReportVideoUploadRequest) GetFileItem() *pop.FileItem { return r.File }

func (r *PddDdkReportVideoUploadRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
