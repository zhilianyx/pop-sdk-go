package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsImgUploadRequest struct {
	pop.BaseRequest
	File *pop.FileItem `json:"file,omitempty"`
}

func (r *PddGoodsImgUploadRequest) GetType() string { return "pdd.goods.img.upload" }

func (r *PddGoodsImgUploadRequest) GetPlatform() int { return 2 }

func (r *PddGoodsImgUploadRequest) GetFileItem() *pop.FileItem { return r.File }

func (r *PddGoodsImgUploadRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
