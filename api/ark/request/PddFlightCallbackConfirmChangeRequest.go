package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFlightCallbackConfirmChangeRequest struct {
	pop.BaseRequest
	ChangeTime *string `json:"change_time,omitempty"`
	ChangeType *int `json:"change_type,omitempty"`
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	OutChangeNo *string `json:"out_change_no,omitempty"`
	OutOrderNo *string `json:"out_order_no,omitempty"`
	ParentTravelSn *string `json:"parent_travel_sn,omitempty"`
	PassengerInfoList []PddFlightCallbackConfirmChangeRequestPassengerInfoListItem `json:"passenger_info_list,omitempty"`
	SubTraceId *string `json:"sub_trace_id,omitempty"`
	TraceId *string `json:"trace_id,omitempty"`
}

func (r *PddFlightCallbackConfirmChangeRequest) GetType() string { return "pdd.flight.callback.confirm.change" }

func (r *PddFlightCallbackConfirmChangeRequest) GetPlatform() int { return 1 }

func (r *PddFlightCallbackConfirmChangeRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "change_time", r.ChangeTime)
	pop.SetParam(m, "change_type", r.ChangeType)
	pop.SetParam(m, "error_code", r.ErrorCode)
	pop.SetParam(m, "error_msg", r.ErrorMsg)
	pop.SetParam(m, "out_change_no", r.OutChangeNo)
	pop.SetParam(m, "out_order_no", r.OutOrderNo)
	pop.SetParam(m, "parent_travel_sn", r.ParentTravelSn)
	pop.SetParam(m, "passenger_info_list", r.PassengerInfoList)
	pop.SetParam(m, "sub_trace_id", r.SubTraceId)
	pop.SetParam(m, "trace_id", r.TraceId)
	return m
}

type PddFlightCallbackConfirmChangeRequestPassengerInfoListItem struct {
	AirportTax *int64 `json:"airport_tax,omitempty"`
	ChangeTicketNo *string `json:"change_ticket_no,omitempty"`
	FuelTax *int64 `json:"fuel_tax,omitempty"`
	IdentityNo *string `json:"identity_no,omitempty"`
	IdentityType *string `json:"identity_type,omitempty"`
	Name *string `json:"name,omitempty"`
	OriginPnr *string `json:"origin_pnr,omitempty"`
	OriginTicketNo *string `json:"origin_ticket_no,omitempty"`
	Pay *int64 `json:"pay,omitempty"`
	PayAirlineTax *int64 `json:"pay_airline_tax,omitempty"`
	PayFee *int64 `json:"pay_fee,omitempty"`
	PayFuelTax *int64 `json:"pay_fuel_tax,omitempty"`
	PayPrice *int64 `json:"pay_price,omitempty"`
	Price *int64 `json:"price,omitempty"`
	SubOutChangeNo *string `json:"sub_out_change_no,omitempty"`
	TravelSn *string `json:"travel_sn,omitempty"`
}
