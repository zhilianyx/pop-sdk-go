package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOauthGoodsPromUrlGenerateRequest struct {
	pop.BaseRequest
	CashGiftId *int64 `json:"cash_gift_id,omitempty"`
	CashGiftName *string `json:"cash_gift_name,omitempty"`
	CustomParameters *string `json:"custom_parameters,omitempty"`
	ForceDuoId *bool `json:"force_duo_id,omitempty"`
	GenerateAuthorityUrl *bool `json:"generate_authority_url,omitempty"`
	GenerateMallCollectCoupon *bool `json:"generate_mall_collect_coupon,omitempty"`
	GenerateSchemaUrl *bool `json:"generate_schema_url,omitempty"`
	GenerateShortUrl *bool `json:"generate_short_url,omitempty"`
	GenerateWeApp *bool `json:"generate_we_app,omitempty"`
	GenerateWeAppLongLink *bool `json:"generate_we_app_long_link,omitempty"`
	GoodsSignList []*string `json:"goods_sign_list,omitempty"`
	MaterialId *string `json:"material_id,omitempty"`
	MultiGroup *bool `json:"multi_group,omitempty"`
	PId *string `json:"p_id,omitempty"`
	SearchId *string `json:"search_id,omitempty"`
	UrlType *int `json:"url_type,omitempty"`
	ZsDuoId *int64 `json:"zs_duo_id,omitempty"`
}

func (r *PddDdkOauthGoodsPromUrlGenerateRequest) GetType() string { return "pdd.ddk.oauth.goods.prom.url.generate" }

func (r *PddDdkOauthGoodsPromUrlGenerateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cash_gift_id", r.CashGiftId)
	pop.SetParam(m, "cash_gift_name", r.CashGiftName)
	pop.SetParam(m, "custom_parameters", r.CustomParameters)
	pop.SetParam(m, "force_duo_id", r.ForceDuoId)
	pop.SetParam(m, "generate_authority_url", r.GenerateAuthorityUrl)
	pop.SetParam(m, "generate_mall_collect_coupon", r.GenerateMallCollectCoupon)
	pop.SetParam(m, "generate_schema_url", r.GenerateSchemaUrl)
	pop.SetParam(m, "generate_short_url", r.GenerateShortUrl)
	pop.SetParam(m, "generate_we_app", r.GenerateWeApp)
	pop.SetParam(m, "generate_we_app_long_link", r.GenerateWeAppLongLink)
	pop.SetParam(m, "goods_sign_list", r.GoodsSignList)
	pop.SetParam(m, "material_id", r.MaterialId)
	pop.SetParam(m, "multi_group", r.MultiGroup)
	pop.SetParam(m, "p_id", r.PId)
	pop.SetParam(m, "search_id", r.SearchId)
	pop.SetParam(m, "url_type", r.UrlType)
	pop.SetParam(m, "zs_duo_id", r.ZsDuoId)
	return m
}
