package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttGoodsQuerySingleRequest struct {
	pop.BaseRequest
	GoodsId *int64 `json:"goods_id,omitempty"`
}

func (r *PddKttGoodsQuerySingleRequest) GetType() string { return "pdd.ktt.goods.query.single" }

func (r *PddKttGoodsQuerySingleRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_id", r.GoodsId)
	return m
}
