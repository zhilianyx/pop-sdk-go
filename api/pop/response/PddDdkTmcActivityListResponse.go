package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkTmcActivityListResponse struct {
	pop.PopBaseResponse
	TmcAtyListResponse *PddDdkTmcActivityListResponseTmcAtyListResponse `json:"tmc_aty_list_response,omitempty"`
}

type PddDdkTmcActivityListResponseTmcAtyListResponse struct {
	QueryEndTime *string `json:"query_end_time,omitempty"`
	QueryStartTime *string `json:"query_start_time,omitempty"`
	TmcAtyVoList []PddDdkTmcActivityListResponseTmcAtyListResponseTmcAtyVoListItem `json:"tmc_aty_vo_list,omitempty"`
	Total *int `json:"total,omitempty"`
}

type PddDdkTmcActivityListResponseTmcAtyListResponseTmcAtyVoListItem struct {
	EndTime *string `json:"end_time,omitempty"`
	Id *int64 `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
	StartTime *string `json:"start_time,omitempty"`
	Type *int `json:"type,omitempty"`
}
