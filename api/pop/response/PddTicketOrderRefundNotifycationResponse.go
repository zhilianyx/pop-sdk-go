package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTicketOrderRefundNotifycationResponse struct {
	pop.PopBaseResponse
	Response *PddTicketOrderRefundNotifycationResponseResponse `json:"response,omitempty"`
}

type PddTicketOrderRefundNotifycationResponseResponse struct {
	Success *bool `json:"success,omitempty"`
}
