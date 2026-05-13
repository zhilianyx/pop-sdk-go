package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkGoodsPromotionUrlGenerateRequest struct {
	pop.BaseRequest
	CashGiftId *int64 `json:"cash_gift_id,omitempty"`
	CashGiftName *string `json:"cash_gift_name,omitempty"`
	CustomParameters *string `json:"custom_parameters,omitempty"`
	GenerateMallCollectCoupon *bool `json:"generate_mall_collect_coupon,omitempty"`
	GenerateSchemaUrl *bool `json:"generate_schema_url,omitempty"`
	GenerateShareImage *bool `json:"generate_share_image,omitempty"`
	GenerateShortLink *bool `json:"generate_short_link,omitempty"`
	GenerateShortUrl *bool `json:"generate_short_url,omitempty"`
	GenerateWeApp *bool `json:"generate_we_app,omitempty"`
	GenerateWeAppLongLink *bool `json:"generate_we_app_long_link,omitempty"`
	GenerateWeixinCode *bool `json:"generate_weixin_code,omitempty"`
	GoodsGenUrlParamList []PddDdkGoodsPromotionUrlGenerateRequestGoodsGenUrlParamListItem `json:"goods_gen_url_param_list,omitempty"`
	GoodsSignList []*string `json:"goods_sign_list,omitempty"`
	MaterialId *string `json:"material_id,omitempty"`
	MultiGroup *bool `json:"multi_group,omitempty"`
	PId *string `json:"p_id,omitempty"`
	SearchId *string `json:"search_id,omitempty"`
	UrlType *int `json:"url_type,omitempty"`
	ZsDuoId *int64 `json:"zs_duo_id,omitempty"`
}

func (r *PddDdkGoodsPromotionUrlGenerateRequest) GetType() string { return "pdd.ddk.goods.promotion.url.generate" }

func (r *PddDdkGoodsPromotionUrlGenerateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cash_gift_id", r.CashGiftId)
	pop.SetParam(m, "cash_gift_name", r.CashGiftName)
	pop.SetParam(m, "custom_parameters", r.CustomParameters)
	pop.SetParam(m, "generate_mall_collect_coupon", r.GenerateMallCollectCoupon)
	pop.SetParam(m, "generate_schema_url", r.GenerateSchemaUrl)
	pop.SetParam(m, "generate_share_image", r.GenerateShareImage)
	pop.SetParam(m, "generate_short_link", r.GenerateShortLink)
	pop.SetParam(m, "generate_short_url", r.GenerateShortUrl)
	pop.SetParam(m, "generate_we_app", r.GenerateWeApp)
	pop.SetParam(m, "generate_we_app_long_link", r.GenerateWeAppLongLink)
	pop.SetParam(m, "generate_weixin_code", r.GenerateWeixinCode)
	pop.SetParam(m, "goods_gen_url_param_list", r.GoodsGenUrlParamList)
	pop.SetParam(m, "goods_sign_list", r.GoodsSignList)
	pop.SetParam(m, "material_id", r.MaterialId)
	pop.SetParam(m, "multi_group", r.MultiGroup)
	pop.SetParam(m, "p_id", r.PId)
	pop.SetParam(m, "search_id", r.SearchId)
	pop.SetParam(m, "url_type", r.UrlType)
	pop.SetParam(m, "zs_duo_id", r.ZsDuoId)
	return m
}

type PddDdkGoodsPromotionUrlGenerateRequestGoodsGenUrlParamListItem struct {
	GoodsSign *string `json:"goods_sign,omitempty"`
	SkuIdCodeList []*string `json:"sku_id_code_list,omitempty"`
	SkuIdList []*int64 `json:"sku_id_list,omitempty"`
}
