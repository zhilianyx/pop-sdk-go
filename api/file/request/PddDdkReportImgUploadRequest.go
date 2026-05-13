package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkReportImgUploadRequest struct {
	pop.BaseRequest
	File *pop.FileItem `json:"file,omitempty"`
}

func (r *PddDdkReportImgUploadRequest) GetType() string { return "pdd.ddk.report.img.upload" }

func (r *PddDdkReportImgUploadRequest) GetPlatform() int { return 2 }

func (r *PddDdkReportImgUploadRequest) GetFileItem() *pop.FileItem { return r.File }

func (r *PddDdkReportImgUploadRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
