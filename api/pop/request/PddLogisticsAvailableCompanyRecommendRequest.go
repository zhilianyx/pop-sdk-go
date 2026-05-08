package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsAvailableCompanyRecommendRequest struct {
	pop.BaseRequest
	CityId []*int64 `json:"city_id,omitempty"`
}

func (r *PddLogisticsAvailableCompanyRecommendRequest) GetType() string { return "pdd.logistics.available.company.recommend" }

func (r *PddLogisticsAvailableCompanyRecommendRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "city_id", r.CityId)
	return m
}
