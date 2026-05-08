package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkOauthGoodsPidQueryResponse struct {
	pop.PopBaseResponse
	PIdQueryResponse *PddDdkOauthGoodsPidQueryResponsePIdQueryResponse `json:"p_id_query_response,omitempty"`
}

type PddDdkOauthGoodsPidQueryResponsePIdQueryResponse struct {
	PIdList []PddDdkOauthGoodsPidQueryResponsePIdQueryResponsePIdListItem `json:"p_id_list,omitempty"`
	TotalCount *int64 `json:"total_count,omitempty"`
}

type PddDdkOauthGoodsPidQueryResponsePIdQueryResponsePIdListItem struct {
	CreateTime *int64 `json:"create_time,omitempty"`
	MediaId *int64 `json:"media_id,omitempty"`
	PidName *string `json:"pid_name,omitempty"`
	PId *string `json:"p_id,omitempty"`
}
