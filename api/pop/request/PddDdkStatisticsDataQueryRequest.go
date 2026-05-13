package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkStatisticsDataQueryRequest struct {
	pop.BaseRequest
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	PeriodType *int `json:"period_type,omitempty"`
	StatisticsType *int `json:"statistics_type,omitempty"`
	Time *string `json:"time,omitempty"`
}

func (r *PddDdkStatisticsDataQueryRequest) GetType() string { return "pdd.ddk.statistics.data.query" }

func (r *PddDdkStatisticsDataQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "period_type", r.PeriodType)
	pop.SetParam(m, "statistics_type", r.StatisticsType)
	pop.SetParam(m, "time", r.Time)
	return m
}
