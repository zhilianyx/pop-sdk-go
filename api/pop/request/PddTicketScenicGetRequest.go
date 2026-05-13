package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTicketScenicGetRequest struct {
	pop.BaseRequest
	CityCode *int64 `json:"city_code,omitempty"`
	LocationType *int `json:"location_type,omitempty"`
	ScenicId *int64 `json:"scenic_id,omitempty"`
	ScenicName *string `json:"scenic_name,omitempty"`
}

func (r *PddTicketScenicGetRequest) GetType() string { return "pdd.ticket.scenic.get" }

func (r *PddTicketScenicGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "city_code", r.CityCode)
	pop.SetParam(m, "location_type", r.LocationType)
	pop.SetParam(m, "scenic_id", r.ScenicId)
	pop.SetParam(m, "scenic_name", r.ScenicName)
	return m
}
