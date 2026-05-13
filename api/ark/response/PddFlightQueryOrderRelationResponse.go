package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFlightQueryOrderRelationResponse struct {
	pop.PopBaseResponse
	QueryOrderRelationResponse *PddFlightQueryOrderRelationResponseQueryOrderRelationResponse `json:"query_order_relation_response,omitempty"`
}

type PddFlightQueryOrderRelationResponseQueryOrderRelationResponse struct {
	TicketInfoList []PddFlightQueryOrderRelationResponseQueryOrderRelationResponseTicketInfoListItem `json:"ticket_info_list,omitempty"`
}

type PddFlightQueryOrderRelationResponseQueryOrderRelationResponseTicketInfoListItem struct {
	TicketNo *string `json:"ticket_no,omitempty"`
	TravelSn *string `json:"travel_sn,omitempty"`
}
