package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkWeappQrcodeUrlGenRequest struct {
	pop.BaseRequest
	CashGiftId *int64 `json:"cash_gift_id,omitempty"`
	CustomParameters *string `json:"custom_parameters,omitempty"`
	GenerateMallCollectCoupon *bool `json:"generate_mall_collect_coupon,omitempty"`
	GoodsSignList []*string `json:"goods_sign_list,omitempty"`
	PId *string `json:"p_id,omitempty"`
	ZsDuoId *int64 `json:"zs_duo_id,omitempty"`
}

func (r *PddDdkWeappQrcodeUrlGenRequest) GetType() string { return "pdd.ddk.weapp.qrcode.url.gen" }

func (r *PddDdkWeappQrcodeUrlGenRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cash_gift_id", r.CashGiftId)
	pop.SetParam(m, "custom_parameters", r.CustomParameters)
	pop.SetParam(m, "generate_mall_collect_coupon", r.GenerateMallCollectCoupon)
	pop.SetParam(m, "goods_sign_list", r.GoodsSignList)
	pop.SetParam(m, "p_id", r.PId)
	pop.SetParam(m, "zs_duo_id", r.ZsDuoId)
	return m
}
