package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFlightCallbackConfirmRefundResponse struct {
	pop.PopBaseResponse
	FlightCallbackConfirmRefundResponse *PddFlightCallbackConfirmRefundResponseFlightCallbackConfirmRefundResponse `json:"flight_callback_confirm_refund_response,omitempty"`
}

type PddFlightCallbackConfirmRefundResponseFlightCallbackConfirmRefundResponse struct {
	Success *bool `json:"success,omitempty"`
}
