package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsTicketProblemTypeGetResponse struct {
	pop.PopBaseResponse
	LogisticsProblemTypeGetResponse *PddLogisticsTicketProblemTypeGetResponseLogisticsProblemTypeGetResponse `json:"logistics_problem_type_get_response,omitempty"`
}

type PddLogisticsTicketProblemTypeGetResponseLogisticsProblemTypeGetResponse struct {
	LogisticsProblemTypeList []PddLogisticsTicketProblemTypeGetResponseLogisticsProblemTypeGetResponseLogisticsProblemTypeListItem `json:"logistics_problem_type_list,omitempty"`
}

type PddLogisticsTicketProblemTypeGetResponseLogisticsProblemTypeGetResponseLogisticsProblemTypeListItem struct {
	Id *int64 `json:"id,omitempty"`
	TypeDesc *string `json:"type_desc,omitempty"`
}
