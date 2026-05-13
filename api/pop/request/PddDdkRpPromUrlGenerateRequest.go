package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkRpPromUrlGenerateRequest struct {
	pop.BaseRequest
	Amount *int64 `json:"amount,omitempty"`
	ChannelType *int `json:"channel_type,omitempty"`
	CustomParameters *string `json:"custom_parameters,omitempty"`
	DiyCouponRebateParam *PddDdkRpPromUrlGenerateRequestDiyCouponRebateParam `json:"diy_coupon_rebate_param,omitempty"`
	DiyOneYuanParam *PddDdkRpPromUrlGenerateRequestDiyOneYuanParam `json:"diy_one_yuan_param,omitempty"`
	DiyPromotionActCollectionParam *PddDdkRpPromUrlGenerateRequestDiyPromotionActCollectionParam `json:"diy_promotion_act_collection_param,omitempty"`
	DiyRedPacketParam *PddDdkRpPromUrlGenerateRequestDiyRedPacketParam `json:"diy_red_packet_param,omitempty"`
	DiySpRedPacketParam *PddDdkRpPromUrlGenerateRequestDiySpRedPacketParam `json:"diy_sp_red_packet_param,omitempty"`
	ForceDuoId *int `json:"force_duo_id,omitempty"`
	GenerateSchemaUrl *bool `json:"generate_schema_url,omitempty"`
	GenerateShortLink *bool `json:"generate_short_link,omitempty"`
	GenerateShortUrl *bool `json:"generate_short_url,omitempty"`
	GenerateWeApp *bool `json:"generate_we_app,omitempty"`
	PIdList []*string `json:"p_id_list,omitempty"`
	ResourceUrlPage *int `json:"resource_url_page,omitempty"`
	ResourceUrlSize *int `json:"resource_url_size,omitempty"`
	ScratchCardAmount *int64 `json:"scratch_card_amount,omitempty"`
	TmccParam *PddDdkRpPromUrlGenerateRequestTmccParam `json:"tmcc_param,omitempty"`
	ZsDuoId *int64 `json:"zs_duo_id,omitempty"`
}

func (r *PddDdkRpPromUrlGenerateRequest) GetType() string { return "pdd.ddk.rp.prom.url.generate" }

func (r *PddDdkRpPromUrlGenerateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "amount", r.Amount)
	pop.SetParam(m, "channel_type", r.ChannelType)
	pop.SetParam(m, "custom_parameters", r.CustomParameters)
	pop.SetParam(m, "diy_coupon_rebate_param", r.DiyCouponRebateParam)
	pop.SetParam(m, "diy_one_yuan_param", r.DiyOneYuanParam)
	pop.SetParam(m, "diy_promotion_act_collection_param", r.DiyPromotionActCollectionParam)
	pop.SetParam(m, "diy_red_packet_param", r.DiyRedPacketParam)
	pop.SetParam(m, "diy_sp_red_packet_param", r.DiySpRedPacketParam)
	pop.SetParam(m, "force_duo_id", r.ForceDuoId)
	pop.SetParam(m, "generate_schema_url", r.GenerateSchemaUrl)
	pop.SetParam(m, "generate_short_link", r.GenerateShortLink)
	pop.SetParam(m, "generate_short_url", r.GenerateShortUrl)
	pop.SetParam(m, "generate_we_app", r.GenerateWeApp)
	pop.SetParam(m, "p_id_list", r.PIdList)
	pop.SetParam(m, "resource_url_page", r.ResourceUrlPage)
	pop.SetParam(m, "resource_url_size", r.ResourceUrlSize)
	pop.SetParam(m, "scratch_card_amount", r.ScratchCardAmount)
	pop.SetParam(m, "tmcc_param", r.TmccParam)
	pop.SetParam(m, "zs_duo_id", r.ZsDuoId)
	return m
}

type PddDdkRpPromUrlGenerateRequestDiyCouponRebateParam struct {
	GoodsSign *string `json:"goods_sign,omitempty"`
}

type PddDdkRpPromUrlGenerateRequestDiyOneYuanParam struct {
	GoodsSign *string `json:"goods_sign,omitempty"`
}

type PddDdkRpPromUrlGenerateRequestDiyPromotionActCollectionParam struct {
	CollectionId *int64 `json:"collection_id,omitempty"`
}

type PddDdkRpPromUrlGenerateRequestDiyRedPacketParam struct {
	AmountProbability []*int64 `json:"amount_probability,omitempty"`
	DisText *bool `json:"dis_text,omitempty"`
	NotShowBackground *bool `json:"not_show_background,omitempty"`
	OptId *int `json:"opt_id,omitempty"`
	RangeItems []PddDdkRpPromUrlGenerateRequestDiyRedPacketParamRangeItemsItem `json:"range_items,omitempty"`
}

type PddDdkRpPromUrlGenerateRequestDiyRedPacketParamRangeItemsItem struct {
	RangeFrom *int64 `json:"range_from,omitempty"`
	RangeId *int `json:"range_id,omitempty"`
	RangeTo *int64 `json:"range_to,omitempty"`
}

type PddDdkRpPromUrlGenerateRequestDiySpRedPacketParam struct {
	GoodsSign *string `json:"goods_sign,omitempty"`
	SkuIdCode *string `json:"sku_id_code,omitempty"`
}

type PddDdkRpPromUrlGenerateRequestTmccParam struct {
	GoodsSigns []*string `json:"goods_signs,omitempty"`
	TmcConfigId *int64 `json:"tmc_config_id,omitempty"`
}
