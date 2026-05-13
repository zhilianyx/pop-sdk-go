package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdyPdpUsersGetResponse struct {
	pop.PopBaseResponse
	DdyPdpUsersGetResponse *PddDdyPdpUsersGetResponseDdyPdpUsersGetResponse `json:"ddy_pdp_users_get_response,omitempty"`
}

type PddDdyPdpUsersGetResponseDdyPdpUsersGetResponse struct {
	TotalResults *int64 `json:"total_results,omitempty"`
	Users []PddDdyPdpUsersGetResponseDdyPdpUsersGetResponseUsersItem `json:"users,omitempty"`
}

type PddDdyPdpUsersGetResponseDdyPdpUsersGetResponseUsersItem struct {
	OwnerId *int64 `json:"owner_id,omitempty"`
	RdsId *string `json:"rds_id,omitempty"`
	Status *int `json:"status,omitempty"`
	HistoryDays *int `json:"history_days,omitempty"`
}
