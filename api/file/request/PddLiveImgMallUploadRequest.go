package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLiveImgMallUploadRequest struct {
	pop.BaseRequest
	File *pop.FileItem `json:"file,omitempty"`
}

func (r *PddLiveImgMallUploadRequest) GetType() string { return "pdd.live.img.mall.upload" }

func (r *PddLiveImgMallUploadRequest) GetPlatform() int { return 2 }

func (r *PddLiveImgMallUploadRequest) GetFileItem() *pop.FileItem { return r.File }

func (r *PddLiveImgMallUploadRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
