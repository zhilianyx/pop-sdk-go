package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsTicketNotifyResponse struct {
	pop.PopBaseResponse
	LogisticsTicketNotifyResponse *PddLogisticsTicketNotifyResponseLogisticsTicketNotifyResponse `json:"logistics_ticket_notify_response,omitempty"`
}

type PddLogisticsTicketNotifyResponseLogisticsTicketNotifyResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
