package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPromotionLimitedQualifiedSkuGetRequest struct {
	pop.BaseRequest
	GoodsId *int64 `json:"goods_id,omitempty"`
}

func (r *PddPromotionLimitedQualifiedSkuGetRequest) GetType() string { return "pdd.promotion.limited.qualified.sku.get" }

func (r *PddPromotionLimitedQualifiedSkuGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "goods_id", r.GoodsId)
	return m
}
