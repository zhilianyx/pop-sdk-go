package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTicketOrderCreateNotifycationResponse struct {
	pop.PopBaseResponse
	Response *PddTicketOrderCreateNotifycationResponseResponse `json:"response,omitempty"`
}

type PddTicketOrderCreateNotifycationResponseResponse struct {
	Success *bool `json:"success,omitempty"`
}
