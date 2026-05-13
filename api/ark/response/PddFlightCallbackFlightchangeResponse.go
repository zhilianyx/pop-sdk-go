package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFlightCallbackFlightchangeResponse struct {
	pop.PopBaseResponse
	FlightCallbackFlightchangeResponse *PddFlightCallbackFlightchangeResponseFlightCallbackFlightchangeResponse `json:"flight_callback_flightchange_response,omitempty"`
}

type PddFlightCallbackFlightchangeResponseFlightCallbackFlightchangeResponse struct {
	Success *bool `json:"success,omitempty"`
}
