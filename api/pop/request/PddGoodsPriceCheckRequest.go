package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsPriceCheckRequest struct {
	pop.BaseRequest
	GoodsId *int64 `json:"goodsId,omitempty"`
}

func (r *PddGoodsPriceCheckRequest) GetType() string { return "pdd.goods.price.check" }

func (r *PddGoodsPriceCheckRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goodsId", r.GoodsId)
	return m
}
