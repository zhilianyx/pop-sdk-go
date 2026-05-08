package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsDetailGetRequest struct {
	pop.BaseRequest
	GoodsId *int64 `json:"goods_id,omitempty"`
}

func (r *PddGoodsDetailGetRequest) GetType() string { return "pdd.goods.detail.get" }

func (r *PddGoodsDetailGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_id", r.GoodsId)
	return m
}
