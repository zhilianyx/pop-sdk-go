package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsSnImgUploadRequest struct {
	pop.BaseRequest
	File *pop.FileItem `json:"file,omitempty"`
}

func (r *PddGoodsSnImgUploadRequest) GetType() string { return "pdd.goods.sn.img.upload" }

func (r *PddGoodsSnImgUploadRequest) GetPlatform() int { return 2 }

func (r *PddGoodsSnImgUploadRequest) GetFileItem() *pop.FileItem { return r.File }

func (r *PddGoodsSnImgUploadRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
