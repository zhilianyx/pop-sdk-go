package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttUserSitePagequeryResponse struct {
	pop.PopBaseResponse
	KttUserSiteListResponse *PddKttUserSitePagequeryResponseKttUserSiteListResponse `json:"ktt_user_site_list_response,omitempty"`
}

type PddKttUserSitePagequeryResponseKttUserSiteListResponse struct {
	SelfSiteInfoList []PddKttUserSitePagequeryResponseKttUserSiteListResponseSelfSiteInfoListItem `json:"self_site_info_list,omitempty"`
	Total *int64 `json:"total,omitempty"`
}

type PddKttUserSitePagequeryResponseKttUserSiteListResponseSelfSiteInfoListItem struct {
	CategoryName *string `json:"category_name,omitempty"`
	CityName *string `json:"city_name,omitempty"`
	DistrictName *string `json:"district_name,omitempty"`
	IsDelete *bool `json:"is_delete,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	ProvinceName *string `json:"province_name,omitempty"`
	ReceiveName *string `json:"receive_name,omitempty"`
	RouteName *string `json:"route_name,omitempty"`
	ShippingAddress *string `json:"shipping_address,omitempty"`
	SiteManagerNickname *string `json:"site_manager_nickname,omitempty"`
	SiteName *string `json:"site_name,omitempty"`
	SiteNo *string `json:"site_no,omitempty"`
}
