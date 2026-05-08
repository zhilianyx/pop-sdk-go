package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkTmcActivityListRequest struct {
	pop.BaseRequest
	PageNum *int `json:"page_num,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	StartTimeLower *string `json:"start_time_lower,omitempty"`
	StartTimeUpper *string `json:"start_time_upper,omitempty"`
}

func (r *PddDdkTmcActivityListRequest) GetType() string { return "pdd.ddk.tmc.activity.list" }

func (r *PddDdkTmcActivityListRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "page_num", r.PageNum)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "start_time_lower", r.StartTimeLower)
	pop.SetParam(m, "start_time_upper", r.StartTimeUpper)
	return m
}
