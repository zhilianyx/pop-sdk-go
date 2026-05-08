package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsAvailableCompanyRecommendResponse struct {
	pop.PopBaseResponse
	Response *PddLogisticsAvailableCompanyRecommendResponseResponse `json:"response,omitempty"`
}

type PddLogisticsAvailableCompanyRecommendResponseResponse struct {
	Result []PddLogisticsAvailableCompanyRecommendResponseResponseResultItem `json:"result,omitempty"`
}

type PddLogisticsAvailableCompanyRecommendResponseResponseResultItem struct {
	CityId *int64 `json:"city_id,omitempty"`
	CompanyId []*int64 `json:"company_id,omitempty"`
}
