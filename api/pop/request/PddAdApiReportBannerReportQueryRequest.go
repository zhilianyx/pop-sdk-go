package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddAdApiReportBannerReportQueryRequest struct {
	pop.BaseRequest
	EndDateString *string `json:"endDateString,omitempty"`
	StartDateString *string `json:"startDateString,omitempty"`
}

func (r *PddAdApiReportBannerReportQueryRequest) GetType() string { return "pdd.ad.api.report.banner.report.query" }

func (r *PddAdApiReportBannerReportQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "endDateString", r.EndDateString)
	pop.SetParam(m, "startDateString", r.StartDateString)
	return m
}
