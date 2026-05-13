package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTicketVerificationNotifycationResponse struct {
	pop.PopBaseResponse
	Response *PddTicketVerificationNotifycationResponseResponse `json:"response,omitempty"`
}

type PddTicketVerificationNotifycationResponseResponse struct {
	Success *bool `json:"success,omitempty"`
}
