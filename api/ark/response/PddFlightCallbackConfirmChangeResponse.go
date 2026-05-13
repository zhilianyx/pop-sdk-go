package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFlightCallbackConfirmChangeResponse struct {
	pop.PopBaseResponse
	FlightCallbackConfirmChangeResponse *PddFlightCallbackConfirmChangeResponseFlightCallbackConfirmChangeResponse `json:"flight_callback_confirm_change_response,omitempty"`
}

type PddFlightCallbackConfirmChangeResponseFlightCallbackConfirmChangeResponse struct {
	Success *bool `json:"success,omitempty"`
}
