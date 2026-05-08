package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkOauthGoodsDetailRequest struct {
	pop.BaseRequest
	CustomParameters *string `json:"custom_parameters,omitempty"`
	GoodsImgType *int `json:"goods_img_type,omitempty"`
	GoodsSign *string `json:"goods_sign,omitempty"`
	NeedSkuInfo *bool `json:"need_sku_info,omitempty"`
	Pid *string `json:"pid,omitempty"`
	SearchId *string `json:"search_id,omitempty"`
	ZsDuoId *int64 `json:"zs_duo_id,omitempty"`
}

func (r *PddDdkOauthGoodsDetailRequest) GetType() string { return "pdd.ddk.oauth.goods.detail" }

func (r *PddDdkOauthGoodsDetailRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "custom_parameters", r.CustomParameters)
	pop.SetParam(m, "goods_img_type", r.GoodsImgType)
	pop.SetParam(m, "goods_sign", r.GoodsSign)
	pop.SetParam(m, "need_sku_info", r.NeedSkuInfo)
	pop.SetParam(m, "pid", r.Pid)
	pop.SetParam(m, "search_id", r.SearchId)
	pop.SetParam(m, "zs_duo_id", r.ZsDuoId)
	return m
}
