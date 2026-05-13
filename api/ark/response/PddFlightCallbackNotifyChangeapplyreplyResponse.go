package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFlightCallbackNotifyChangeapplyreplyResponse struct {
	pop.PopBaseResponse
	FlightCallbackNotifyChangeapplyreplyResponse *PddFlightCallbackNotifyChangeapplyreplyResponseFlightCallbackNotifyChangeapplyreplyResponse `json:"flight_callback_notify_changeapplyreply_response,omitempty"`
}

type PddFlightCallbackNotifyChangeapplyreplyResponseFlightCallbackNotifyChangeapplyreplyResponse struct {
	Success *bool `json:"success,omitempty"`
}
