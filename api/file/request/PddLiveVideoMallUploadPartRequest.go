package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLiveVideoMallUploadPartRequest struct {
	pop.BaseRequest
	PartFile *pop.FileItem `json:"part_file,omitempty"`
	PartNum *string `json:"part_num,omitempty"`
	UploadSign *string `json:"upload_sign,omitempty"`
}

func (r *PddLiveVideoMallUploadPartRequest) GetType() string { return "pdd.live.video.mall.upload.part" }

func (r *PddLiveVideoMallUploadPartRequest) GetPlatform() int { return 2 }

func (r *PddLiveVideoMallUploadPartRequest) GetFileItem() *pop.FileItem { return r.PartFile }

func (r *PddLiveVideoMallUploadPartRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "part_num", r.PartNum)
	pop.SetParam(m, "upload_sign", r.UploadSign)
	return m
}
