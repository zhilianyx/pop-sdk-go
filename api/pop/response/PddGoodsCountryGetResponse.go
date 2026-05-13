package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsCountryGetResponse struct {
	pop.PopBaseResponse
	GoodsCountryGetResponse *PddGoodsCountryGetResponseGoodsCountryGetResponse `json:"goods_country_get_response,omitempty"`
}

type PddGoodsCountryGetResponseGoodsCountryGetResponse struct {
	CountryList []PddGoodsCountryGetResponseGoodsCountryGetResponseCountryListItem `json:"country_list,omitempty"`
}

type PddGoodsCountryGetResponseGoodsCountryGetResponseCountryListItem struct {
	CountryId *int64 `json:"country_id,omitempty"`
	CountryName *string `json:"country_name,omitempty"`
}
