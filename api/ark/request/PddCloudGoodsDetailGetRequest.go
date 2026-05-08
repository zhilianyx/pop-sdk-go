package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudGoodsDetailGetRequest struct {
	pop.BaseRequest
	ExtendProps *string `json:"extend_props,omitempty"`
	GoodsId *int64 `json:"goods_id,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
}

func (r *PddCloudGoodsDetailGetRequest) GetType() string { return "pdd.cloud.goods.detail.get" }

func (r *PddCloudGoodsDetailGetRequest) GetPlatform() int { return 1 }

func (r *PddCloudGoodsDetailGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "extend_props", r.ExtendProps)
	pop.SetParam(m, "goods_id", r.GoodsId)
	pop.SetParam(m, "mall_id", r.MallId)
	return m
}
