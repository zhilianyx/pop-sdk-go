package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddAdApiReportStarMallReportQueryRequest struct {
	pop.BaseRequest
	DimensionType *int `json:"dimensionType,omitempty"`
	EndDateString *string `json:"endDateString,omitempty"`
	PromotionBrandReport *PddAdApiReportStarMallReportQueryRequestPromotionBrandReport `json:"promotionBrandReport,omitempty"`
	StartDateString *string `json:"startDateString,omitempty"`
}

func (r *PddAdApiReportStarMallReportQueryRequest) GetType() string { return "pdd.ad.api.report.star.mall.report.query" }

func (r *PddAdApiReportStarMallReportQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "dimensionType", r.DimensionType)
	pop.SetParam(m, "endDateString", r.EndDateString)
	pop.SetParam(m, "promotionBrandReport", r.PromotionBrandReport)
	pop.SetParam(m, "startDateString", r.StartDateString)
	return m
}

type PddAdApiReportStarMallReportQueryRequestPromotionBrandReport struct {
	PageNumber *int `json:"pageNumber,omitempty"`
	PageSize *int `json:"pageSize,omitempty"`
	SearchAdName *string `json:"searchAdName,omitempty"`
}
