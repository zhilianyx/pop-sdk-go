package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOauthResourceUrlGenResponse struct {
	pop.PopBaseResponse
	ResourceUrlResponse *PddDdkOauthResourceUrlGenResponseResourceUrlResponse `json:"resource_url_response,omitempty"`
}

type PddDdkOauthResourceUrlGenResponseResourceUrlResponse struct {
	MultiUrlList *PddDdkOauthResourceUrlGenResponseResourceUrlResponseMultiUrlList `json:"multi_url_list,omitempty"`
	Sign *string `json:"sign,omitempty"`
	SingleUrlList *PddDdkOauthResourceUrlGenResponseResourceUrlResponseSingleUrlList `json:"single_url_list,omitempty"`
	WeAppInfo *PddDdkOauthResourceUrlGenResponseResourceUrlResponseWeAppInfo `json:"we_app_info,omitempty"`
}

type PddDdkOauthResourceUrlGenResponseResourceUrlResponseMultiUrlList struct {
	ShortUrl *string `json:"short_url,omitempty"`
	Url *string `json:"url,omitempty"`
}

type PddDdkOauthResourceUrlGenResponseResourceUrlResponseSingleUrlList struct {
	ShortUrl *string `json:"short_url,omitempty"`
	Url *string `json:"url,omitempty"`
}

type PddDdkOauthResourceUrlGenResponseResourceUrlResponseWeAppInfo struct {
	AppId *string `json:"app_id,omitempty"`
	BannerUrl *string `json:"banner_url,omitempty"`
	Desc *string `json:"desc,omitempty"`
	PagePath *string `json:"page_path,omitempty"`
	SourceDisplayName *string `json:"source_display_name,omitempty"`
	Title *string `json:"title,omitempty"`
	UserName *string `json:"user_name,omitempty"`
	WeAppIconUrl *string `json:"we_app_icon_url,omitempty"`
}
