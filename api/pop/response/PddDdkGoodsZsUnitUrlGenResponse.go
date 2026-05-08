package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkGoodsZsUnitUrlGenResponse struct {
	pop.PopBaseResponse
	GoodsZsUnitGenerateResponse *PddDdkGoodsZsUnitUrlGenResponseGoodsZsUnitGenerateResponse `json:"goods_zs_unit_generate_response,omitempty"`
}

type PddDdkGoodsZsUnitUrlGenResponseGoodsZsUnitGenerateResponse struct {
	MobileShortUrl *string `json:"mobile_short_url,omitempty"`
	MobileUrl *string `json:"mobile_url,omitempty"`
	MultiGroupMobileShortUrl *string `json:"multi_group_mobile_short_url,omitempty"`
	MultiGroupMobileUrl *string `json:"multi_group_mobile_url,omitempty"`
	MultiGroupShortUrl *string `json:"multi_group_short_url,omitempty"`
	MultiGroupUrl *string `json:"multi_group_url,omitempty"`
	ShortUrl *string `json:"short_url,omitempty"`
	Url *string `json:"url,omitempty"`
	WeixinShortLink *string `json:"weixin_short_link,omitempty"`
	WeixinLongLink *string `json:"weixin_long_link,omitempty"`
}
