package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkResourceUrlGenResponse struct {
	pop.PopBaseResponse
	ResourceUrlResponse *PddDdkResourceUrlGenResponseResourceUrlResponse `json:"resource_url_response,omitempty"`
}

type PddDdkResourceUrlGenResponseResourceUrlResponse struct {
	MultiUrlList *PddDdkResourceUrlGenResponseResourceUrlResponseMultiUrlList `json:"multi_url_list,omitempty"`
	Sign *string `json:"sign,omitempty"`
	SingleUrlList *PddDdkResourceUrlGenResponseResourceUrlResponseSingleUrlList `json:"single_url_list,omitempty"`
	WeAppInfo *PddDdkResourceUrlGenResponseResourceUrlResponseWeAppInfo `json:"we_app_info,omitempty"`
}

type PddDdkResourceUrlGenResponseResourceUrlResponseMultiUrlList struct {
	ShortUrl *string `json:"short_url,omitempty"`
	Url *string `json:"url,omitempty"`
}

type PddDdkResourceUrlGenResponseResourceUrlResponseSingleUrlList struct {
	ShortUrl *string `json:"short_url,omitempty"`
	Url *string `json:"url,omitempty"`
}

type PddDdkResourceUrlGenResponseResourceUrlResponseWeAppInfo struct {
	AppId *string `json:"app_id,omitempty"`
	BannerUrl *string `json:"banner_url,omitempty"`
	Desc *string `json:"desc,omitempty"`
	PagePath *string `json:"page_path,omitempty"`
	SourceDisplayName *string `json:"source_display_name,omitempty"`
	Title *string `json:"title,omitempty"`
	UserName *string `json:"user_name,omitempty"`
	WeAppIconUrl *string `json:"we_app_icon_url,omitempty"`
}
