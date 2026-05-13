package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddAdApiReportLivingReportQueryRequest struct {
	pop.BaseRequest
	EndDateString *string `json:"endDateString,omitempty"`
	StartDateString *string `json:"startDateString,omitempty"`
}

func (r *PddAdApiReportLivingReportQueryRequest) GetType() string { return "pdd.ad.api.report.living.report.query" }

func (r *PddAdApiReportLivingReportQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "endDateString", r.EndDateString)
	pop.SetParam(m, "startDateString", r.StartDateString)
	return m
}
