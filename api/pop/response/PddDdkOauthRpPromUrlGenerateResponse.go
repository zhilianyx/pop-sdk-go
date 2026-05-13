package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOauthRpPromUrlGenerateResponse struct {
	pop.PopBaseResponse
	RpPromotionUrlGenerateResponse *PddDdkOauthRpPromUrlGenerateResponseRpPromotionUrlGenerateResponse `json:"rp_promotion_url_generate_response,omitempty"`
}

type PddDdkOauthRpPromUrlGenerateResponseRpPromotionUrlGenerateResponse struct {
	ResourceList []PddDdkOauthRpPromUrlGenerateResponseRpPromotionUrlGenerateResponseResourceListItem `json:"resource_list,omitempty"`
	UrlList []PddDdkOauthRpPromUrlGenerateResponseRpPromotionUrlGenerateResponseUrlListItem `json:"url_list,omitempty"`
}

type PddDdkOauthRpPromUrlGenerateResponseRpPromotionUrlGenerateResponseResourceListItem struct {
	Desc *string `json:"desc,omitempty"`
	Url *string `json:"url,omitempty"`
}

type PddDdkOauthRpPromUrlGenerateResponseRpPromotionUrlGenerateResponseUrlListItem struct {
	MobileShortUrl *string `json:"mobile_short_url,omitempty"`
	MobileUrl *string `json:"mobile_url,omitempty"`
	MultiGroupMobileShortUrl *string `json:"multi_group_mobile_short_url,omitempty"`
	MultiGroupMobileUrl *string `json:"multi_group_mobile_url,omitempty"`
	MultiGroupShortUrl *string `json:"multi_group_short_url,omitempty"`
	MultiGroupUrl *string `json:"multi_group_url,omitempty"`
	SchemaUrl *string `json:"schema_url,omitempty"`
	ShortUrl *string `json:"short_url,omitempty"`
	TzSchemaUrl *string `json:"tz_schema_url,omitempty"`
	Url *string `json:"url,omitempty"`
	WeAppInfo *PddDdkOauthRpPromUrlGenerateResponseRpPromotionUrlGenerateResponseUrlListItemWeAppInfo `json:"we_app_info,omitempty"`
	WeixinShortLink *string `json:"weixin_short_link,omitempty"`
}

type PddDdkOauthRpPromUrlGenerateResponseRpPromotionUrlGenerateResponseUrlListItemWeAppInfo struct {
	AppId *string `json:"app_id,omitempty"`
	BannerUrl *string `json:"banner_url,omitempty"`
	Desc *string `json:"desc,omitempty"`
	PagePath *string `json:"page_path,omitempty"`
	SourceDisplayName *string `json:"source_display_name,omitempty"`
	Title *string `json:"title,omitempty"`
	UserName *string `json:"user_name,omitempty"`
	WeAppIconUrl *string `json:"we_app_icon_url,omitempty"`
}
