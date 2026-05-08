package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsFilespaceImageUploadRequest struct {
	pop.BaseRequest
	File *pop.FileItem `json:"file,omitempty"`
}

func (r *PddGoodsFilespaceImageUploadRequest) GetType() string { return "pdd.goods.filespace.image.upload" }

func (r *PddGoodsFilespaceImageUploadRequest) GetPlatform() int { return 2 }

func (r *PddGoodsFilespaceImageUploadRequest) GetFileItem() *pop.FileItem { return r.File }

func (r *PddGoodsFilespaceImageUploadRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
