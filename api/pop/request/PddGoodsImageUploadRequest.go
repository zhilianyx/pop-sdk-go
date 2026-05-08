package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsImageUploadRequest struct {
	pop.BaseRequest
	Image *string `json:"image,omitempty"`
}

func (r *PddGoodsImageUploadRequest) GetType() string { return "pdd.goods.image.upload" }

func (r *PddGoodsImageUploadRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "image", r.Image)
	return m
}
