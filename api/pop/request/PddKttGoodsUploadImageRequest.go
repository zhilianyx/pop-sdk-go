package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttGoodsUploadImageRequest struct {
	pop.BaseRequest
	Url *string `json:"url,omitempty"`
}

func (r *PddKttGoodsUploadImageRequest) GetType() string { return "pdd.ktt.goods.upload.image" }

func (r *PddKttGoodsUploadImageRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "url", r.Url)
	return m
}
