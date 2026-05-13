package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttGroupQueryListResponse struct {
	pop.PopBaseResponse
	KttGroupQueryListResponse *PddKttGroupQueryListResponseKttGroupQueryListResponse `json:"ktt_group_query_list_response,omitempty"`
}

type PddKttGroupQueryListResponseKttGroupQueryListResponse struct {
	ActivityList []PddKttGroupQueryListResponseKttGroupQueryListResponseActivityListItem `json:"activity_list,omitempty"`
	Total *int64 `json:"total,omitempty"`
}

type PddKttGroupQueryListResponseKttGroupQueryListResponseActivityListItem struct {
	ActivityNo *string `json:"activity_no,omitempty"`
	CreateTime *int64 `json:"create_time,omitempty"`
	EndTime *int64 `json:"end_time,omitempty"`
	IsHelpSell *int `json:"is_help_sell,omitempty"`
	StartTime *int64 `json:"start_time,omitempty"`
	Status *int `json:"status,omitempty"`
	Title *string `json:"title,omitempty"`
	UpdateTime *int64 `json:"update_time,omitempty"`
}
