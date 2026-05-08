package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddGoodsCpsUnitDeleteRequest struct {
	pop.BaseRequest
	GoodsId *int64 `json:"goods_id,omitempty"`
}

func (r *PddGoodsCpsUnitDeleteRequest) GetType() string { return "pdd.goods.cps.unit.delete" }

func (r *PddGoodsCpsUnitDeleteRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_id", r.GoodsId)
	return m
}
