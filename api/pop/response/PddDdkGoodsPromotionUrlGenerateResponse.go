package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkGoodsPromotionUrlGenerateResponse struct {
	pop.PopBaseResponse
	GoodsPromotionUrlGenerateResponse *PddDdkGoodsPromotionUrlGenerateResponseGoodsPromotionUrlGenerateResponse `json:"goods_promotion_url_generate_response,omitempty"`
}

type PddDdkGoodsPromotionUrlGenerateResponseGoodsPromotionUrlGenerateResponse struct {
	GoodsPromotionUrlList []PddDdkGoodsPromotionUrlGenerateResponseGoodsPromotionUrlGenerateResponseGoodsPromotionUrlListItem `json:"goods_promotion_url_list,omitempty"`
}

type PddDdkGoodsPromotionUrlGenerateResponseGoodsPromotionUrlGenerateResponseGoodsPromotionUrlListItem struct {
	MobileShortUrl *string `json:"mobile_short_url,omitempty"`
	MobileUrl *string `json:"mobile_url,omitempty"`
	SchemaUrl *string `json:"schema_url,omitempty"`
	ShareImageUrl *string `json:"share_image_url,omitempty"`
	ShortUrl *string `json:"short_url,omitempty"`
	TzSchemaUrl *string `json:"tz_schema_url,omitempty"`
	Url *string `json:"url,omitempty"`
	WeAppInfo *PddDdkGoodsPromotionUrlGenerateResponseGoodsPromotionUrlGenerateResponseGoodsPromotionUrlListItemWeAppInfo `json:"we_app_info,omitempty"`
	WeixinCode *string `json:"weixin_code,omitempty"`
	WeixinLongLink *string `json:"weixin_long_link,omitempty"`
	WeixinShortLink *string `json:"weixin_short_link,omitempty"`
}

type PddDdkGoodsPromotionUrlGenerateResponseGoodsPromotionUrlGenerateResponseGoodsPromotionUrlListItemWeAppInfo struct {
	AppId *string `json:"app_id,omitempty"`
	BannerUrl *string `json:"banner_url,omitempty"`
	Desc *string `json:"desc,omitempty"`
	PagePath *string `json:"page_path,omitempty"`
	SourceDisplayName *string `json:"source_display_name,omitempty"`
	Title *string `json:"title,omitempty"`
	UserName *string `json:"user_name,omitempty"`
	WeAppIconUrl *string `json:"we_app_icon_url,omitempty"`
}
