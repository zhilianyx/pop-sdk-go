package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkGoodsPidGenerateResponse struct {
	pop.PopBaseResponse
	PIdGenerateResponse *PddDdkGoodsPidGenerateResponsePIdGenerateResponse `json:"p_id_generate_response,omitempty"`
}

type PddDdkGoodsPidGenerateResponsePIdGenerateResponse struct {
	PIdList []PddDdkGoodsPidGenerateResponsePIdGenerateResponsePIdListItem `json:"p_id_list,omitempty"`
	RemainPidCount *int `json:"remain_pid_count,omitempty"`
}

type PddDdkGoodsPidGenerateResponsePIdGenerateResponsePIdListItem struct {
	CreateTime *int64 `json:"create_time,omitempty"`
	PidName *string `json:"pid_name,omitempty"`
	PId *string `json:"p_id,omitempty"`
	MediaId *int64 `json:"media_id,omitempty"`
}
