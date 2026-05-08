package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddFlightCallbackConfirmOrderResponse struct {
	pop.PopBaseResponse
	FlightCallbackConfirmOrderResponse *PddFlightCallbackConfirmOrderResponseFlightCallbackConfirmOrderResponse `json:"flight_callback_confirm_order_response,omitempty"`
}

type PddFlightCallbackConfirmOrderResponseFlightCallbackConfirmOrderResponse struct {
	Success *bool `json:"success,omitempty"`
}
