package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsInformationGetRequest struct {
	pop.BaseRequest
	GoodsId *int64 `json:"goods_id,omitempty"`
}

func (r *PddGoodsInformationGetRequest) GetType() string { return "pdd.goods.information.get" }

func (r *PddGoodsInformationGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_id", r.GoodsId)
	return m
}
