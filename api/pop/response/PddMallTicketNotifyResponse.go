package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallTicketNotifyResponse struct {
	pop.PopBaseResponse
	MallTicketNotifyRespone *PddMallTicketNotifyResponseMallTicketNotifyRespone `json:"mall_ticket_notify_respone,omitempty"`
}

type PddMallTicketNotifyResponseMallTicketNotifyRespone struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
