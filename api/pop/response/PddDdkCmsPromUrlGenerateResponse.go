package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkCmsPromUrlGenerateResponse struct {
	pop.PopBaseResponse
	CmsPromotionUrlGenerateResponse *PddDdkCmsPromUrlGenerateResponseCmsPromotionUrlGenerateResponse `json:"cms_promotion_url_generate_response,omitempty"`
}

type PddDdkCmsPromUrlGenerateResponseCmsPromotionUrlGenerateResponse struct {
	Total *int `json:"total,omitempty"`
	UrlList []PddDdkCmsPromUrlGenerateResponseCmsPromotionUrlGenerateResponseUrlListItem `json:"url_list,omitempty"`
}

type PddDdkCmsPromUrlGenerateResponseCmsPromotionUrlGenerateResponseUrlListItem struct {
	MobileShortUrl *string `json:"mobile_short_url,omitempty"`
	MobileUrl *string `json:"mobile_url,omitempty"`
	MultiGroupMobileShortUrl *string `json:"multi_group_mobile_short_url,omitempty"`
	MultiGroupMobileUrl *string `json:"multi_group_mobile_url,omitempty"`
	MultiGroupShortUrl *string `json:"multi_group_short_url,omitempty"`
	MultiGroupUrl *string `json:"multi_group_url,omitempty"`
	MultiUrlList *PddDdkCmsPromUrlGenerateResponseCmsPromotionUrlGenerateResponseUrlListItemMultiUrlList `json:"multi_url_list,omitempty"`
	ShortUrl *string `json:"short_url,omitempty"`
	Sign *string `json:"sign,omitempty"`
	SingleUrlList *PddDdkCmsPromUrlGenerateResponseCmsPromotionUrlGenerateResponseUrlListItemSingleUrlList `json:"single_url_list,omitempty"`
	Url *string `json:"url,omitempty"`
	WeAppInfo *PddDdkCmsPromUrlGenerateResponseCmsPromotionUrlGenerateResponseUrlListItemWeAppInfo `json:"we_app_info,omitempty"`
}

type PddDdkCmsPromUrlGenerateResponseCmsPromotionUrlGenerateResponseUrlListItemMultiUrlList struct {
	MobileShortUrl *string `json:"mobile_short_url,omitempty"`
	MobileUrl *string `json:"mobile_url,omitempty"`
	SchemaUrl *string `json:"schema_url,omitempty"`
	ShortUrl *string `json:"short_url,omitempty"`
	TzSchemaUrl *string `json:"tz_schema_url,omitempty"`
	Url *string `json:"url,omitempty"`
}

type PddDdkCmsPromUrlGenerateResponseCmsPromotionUrlGenerateResponseUrlListItemSingleUrlList struct {
	MobileShortUrl *string `json:"mobile_short_url,omitempty"`
	MobileUrl *string `json:"mobile_url,omitempty"`
	SchemaUrl *string `json:"schema_url,omitempty"`
	ShortUrl *string `json:"short_url,omitempty"`
	TzSchemaUrl *string `json:"tz_schema_url,omitempty"`
	Url *string `json:"url,omitempty"`
}

type PddDdkCmsPromUrlGenerateResponseCmsPromotionUrlGenerateResponseUrlListItemWeAppInfo struct {
	AppId *string `json:"app_id,omitempty"`
	BannerUrl *string `json:"banner_url,omitempty"`
	Desc *string `json:"desc,omitempty"`
	PagePath *string `json:"page_path,omitempty"`
	SourceDisplayName *string `json:"source_display_name,omitempty"`
	Title *string `json:"title,omitempty"`
	UserName *string `json:"user_name,omitempty"`
	WeAppIconUrl *string `json:"we_app_icon_url,omitempty"`
}
