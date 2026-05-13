package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsVideoUploadRequest struct {
	pop.BaseRequest
	File *pop.FileItem `json:"file,omitempty"`
}

func (r *PddGoodsVideoUploadRequest) GetType() string { return "pdd.goods.video.upload" }

func (r *PddGoodsVideoUploadRequest) GetPlatform() int { return 2 }

func (r *PddGoodsVideoUploadRequest) GetFileItem() *pop.FileItem { return r.File }

func (r *PddGoodsVideoUploadRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
