package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTicketOrderRefundNotifycationResponse struct {
	pop.PopBaseResponse
	Response *PddTicketOrderRefundNotifycationResponseResponse `json:"response,omitempty"`
}

type PddTicketOrderRefundNotifycationResponseResponse struct {
	Success *bool `json:"success,omitempty"`
}
