package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsSpecGetRequest struct {
	pop.BaseRequest
	CatId *int64 `json:"cat_id,omitempty"`
}

func (r *PddGoodsSpecGetRequest) GetType() string { return "pdd.goods.spec.get" }

func (r *PddGoodsSpecGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cat_id", r.CatId)
	return m
}
