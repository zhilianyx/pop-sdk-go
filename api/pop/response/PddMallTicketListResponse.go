package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallTicketListResponse struct {
	pop.PopBaseResponse
	MallTicketListResponse *PddMallTicketListResponseMallTicketListResponse `json:"mall_ticket_list_response,omitempty"`
}

type PddMallTicketListResponseMallTicketListResponse struct {
	List []PddMallTicketListResponseMallTicketListResponseListItem `json:"list,omitempty"`
	Total *int `json:"total,omitempty"`
}

type PddMallTicketListResponseMallTicketListResponseListItem struct {
	CreatedAt *int `json:"created_at,omitempty"`
	CreateType *int `json:"create_type,omitempty"`
	Deadline *int `json:"deadline,omitempty"`
	Description *string `json:"description,omitempty"`
	Id *string `json:"id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	Progress *int `json:"progress,omitempty"`
	Question *string `json:"question,omitempty"`
	TypeDesc *string `json:"type_desc,omitempty"`
	TypeId *int `json:"type_id,omitempty"`
}
