package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddFlightCallbackConfirmRefundRequest struct {
	pop.BaseRequest
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	OutOrderNo *string `json:"out_order_no,omitempty"`
	OutRefundNo *string `json:"out_refund_no,omitempty"`
	ParentTravelSn *string `json:"parent_travel_sn,omitempty"`
	PassengerInfoList []PddFlightCallbackConfirmRefundRequestPassengerInfoListItem `json:"passenger_info_list,omitempty"`
	RefundCallbackType *int `json:"refund_callback_type,omitempty"`
	RefundStatus *int `json:"refund_status,omitempty"`
	RefundTime *string `json:"refund_time,omitempty"`
	SubRefundInfoList []PddFlightCallbackConfirmRefundRequestSubRefundInfoListItem `json:"sub_refund_info_list,omitempty"`
	TraceId *string `json:"trace_id,omitempty"`
}

func (r *PddFlightCallbackConfirmRefundRequest) GetType() string { return "pdd.flight.callback.confirm.refund" }

func (r *PddFlightCallbackConfirmRefundRequest) GetPlatform() int { return 1 }

func (r *PddFlightCallbackConfirmRefundRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "error_code", r.ErrorCode)
	pop.SetParam(m, "error_msg", r.ErrorMsg)
	pop.SetParam(m, "out_order_no", r.OutOrderNo)
	pop.SetParam(m, "out_refund_no", r.OutRefundNo)
	pop.SetParam(m, "parent_travel_sn", r.ParentTravelSn)
	pop.SetParam(m, "passenger_info_list", r.PassengerInfoList)
	pop.SetParam(m, "refund_callback_type", r.RefundCallbackType)
	pop.SetParam(m, "refund_status", r.RefundStatus)
	pop.SetParam(m, "refund_time", r.RefundTime)
	pop.SetParam(m, "sub_refund_info_list", r.SubRefundInfoList)
	pop.SetParam(m, "trace_id", r.TraceId)
	return m
}

type PddFlightCallbackConfirmRefundRequestPassengerInfoListItem struct {
	Name *string `json:"name,omitempty"`
	RefundAirportTax *int64 `json:"refund_airport_tax,omitempty"`
	RefundFee *int64 `json:"refund_fee,omitempty"`
	RefundFuelTax *int64 `json:"refund_fuel_tax,omitempty"`
	RefundSettlePrice *int64 `json:"refund_settle_price,omitempty"`
	SubOutRefundNo *string `json:"sub_out_refund_no,omitempty"`
	TicketNo *string `json:"ticket_no,omitempty"`
	TravelSn *string `json:"travel_sn,omitempty"`
}

type PddFlightCallbackConfirmRefundRequestSubRefundInfoListItem struct {
	No *string `json:"no,omitempty"`
	PassengerInfoList []PddFlightCallbackConfirmRefundRequestSubRefundInfoListItemPassengerInfoListItem `json:"passenger_info_list,omitempty"`
}

type PddFlightCallbackConfirmRefundRequestSubRefundInfoListItemPassengerInfoListItem struct {
	Name *string `json:"name,omitempty"`
	RefundAirportTax *int64 `json:"refund_airport_tax,omitempty"`
	RefundFee *int64 `json:"refund_fee,omitempty"`
	RefundFuelTax *int64 `json:"refund_fuel_tax,omitempty"`
	RefundSettlePrice *int64 `json:"refund_settle_price,omitempty"`
	SubOutRefundNo *string `json:"sub_out_refund_no,omitempty"`
	TicketNo *string `json:"ticket_no,omitempty"`
	TravelSn *string `json:"travel_sn,omitempty"`
}
