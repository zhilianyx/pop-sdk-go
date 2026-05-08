package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsCompaniesGetResponse struct {
	pop.PopBaseResponse
	LogisticsCompaniesGetResponse *PddLogisticsCompaniesGetResponseLogisticsCompaniesGetResponse `json:"logistics_companies_get_response,omitempty"`
}

type PddLogisticsCompaniesGetResponseLogisticsCompaniesGetResponse struct {
	LogisticsCompanies []PddLogisticsCompaniesGetResponseLogisticsCompaniesGetResponseLogisticsCompaniesItem `json:"logistics_companies,omitempty"`
}

type PddLogisticsCompaniesGetResponseLogisticsCompaniesGetResponseLogisticsCompaniesItem struct {
	Available *int `json:"available,omitempty"`
	Id *int64 `json:"id,omitempty"`
	LogisticsCompany *string `json:"logistics_company,omitempty"`
	Code *string `json:"code,omitempty"`
}
