package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkGoodsPidQueryResponse struct {
	pop.PopBaseResponse
	PIdQueryResponse *PddDdkGoodsPidQueryResponsePIdQueryResponse `json:"p_id_query_response,omitempty"`
}

type PddDdkGoodsPidQueryResponsePIdQueryResponse struct {
	PIdList []PddDdkGoodsPidQueryResponsePIdQueryResponsePIdListItem `json:"p_id_list,omitempty"`
	TotalCount *int64 `json:"total_count,omitempty"`
}

type PddDdkGoodsPidQueryResponsePIdQueryResponsePIdListItem struct {
	CreateTime *int64 `json:"create_time,omitempty"`
	MediaId *int64 `json:"media_id,omitempty"`
	PidName *string `json:"pid_name,omitempty"`
	PId *string `json:"p_id,omitempty"`
	Status *int `json:"status,omitempty"`
}
