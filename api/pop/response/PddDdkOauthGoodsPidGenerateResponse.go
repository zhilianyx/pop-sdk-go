package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOauthGoodsPidGenerateResponse struct {
	pop.PopBaseResponse
	PIdGenerateResponse *PddDdkOauthGoodsPidGenerateResponsePIdGenerateResponse `json:"p_id_generate_response,omitempty"`
}

type PddDdkOauthGoodsPidGenerateResponsePIdGenerateResponse struct {
	PIdList []PddDdkOauthGoodsPidGenerateResponsePIdGenerateResponsePIdListItem `json:"p_id_list,omitempty"`
	RemainPidCount *int `json:"remain_pid_count,omitempty"`
}

type PddDdkOauthGoodsPidGenerateResponsePIdGenerateResponsePIdListItem struct {
	CreateTime *int64 `json:"create_time,omitempty"`
	MediaId *int64 `json:"media_id,omitempty"`
	PidName *string `json:"pid_name,omitempty"`
	PId *string `json:"p_id,omitempty"`
}
