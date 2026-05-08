package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkReportVideoUploadPartRequest struct {
	pop.BaseRequest
	PartFile *pop.FileItem `json:"part_file,omitempty"`
	PartNum *string `json:"part_num,omitempty"`
	UploadSign *string `json:"upload_sign,omitempty"`
}

func (r *PddDdkReportVideoUploadPartRequest) GetType() string { return "pdd.ddk.report.video.upload.part" }

func (r *PddDdkReportVideoUploadPartRequest) GetPlatform() int { return 2 }

func (r *PddDdkReportVideoUploadPartRequest) GetFileItem() *pop.FileItem { return r.PartFile }

func (r *PddDdkReportVideoUploadPartRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "part_num", r.PartNum)
	pop.SetParam(m, "upload_sign", r.UploadSign)
	return m
}
