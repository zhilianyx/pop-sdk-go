package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddMallTicketDetailResponse struct {
	pop.PopBaseResponse
	MallTicketDetailResponse *PddMallTicketDetailResponseMallTicketDetailResponse `json:"mall_ticket_detail_response,omitempty"`
}

type PddMallTicketDetailResponseMallTicketDetailResponse struct {
	AttachUrl []PddMallTicketDetailResponseMallTicketDetailResponseAttachUrlItem `json:"attach_url,omitempty"`
	CreatedAt *int `json:"created_at,omitempty"`
	CreateType *int `json:"create_type,omitempty"`
	Deadline *int `json:"deadline,omitempty"`
	Description *string `json:"description,omitempty"`
	HistoryRecord []PddMallTicketDetailResponseMallTicketDetailResponseHistoryRecordItem `json:"history_record,omitempty"`
	Id *string `json:"id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	Progress *int `json:"progress,omitempty"`
	Question *string `json:"question,omitempty"`
	TypeDesc *string `json:"type_desc,omitempty"`
	TypeId *int `json:"type_id,omitempty"`
}

type PddMallTicketDetailResponseMallTicketDetailResponseAttachUrlItem struct {
	Url *string `json:"url,omitempty"`
}

type PddMallTicketDetailResponseMallTicketDetailResponseHistoryRecordItem struct {
	AttachUrl []PddMallTicketDetailResponseMallTicketDetailResponseHistoryRecordItemAttachUrlItem `json:"attach_url,omitempty"`
	Content *string `json:"content,omitempty"`
	CreatedAt *int `json:"created_at,omitempty"`
	Detail *string `json:"detail,omitempty"`
	Role *int `json:"role,omitempty"`
}

type PddMallTicketDetailResponseMallTicketDetailResponseHistoryRecordItemAttachUrlItem struct {
	Url *string `json:"url,omitempty"`
}
