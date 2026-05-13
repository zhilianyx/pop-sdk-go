package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFlightCallbackConfirmOrderRequest struct {
	pop.BaseRequest
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
	FlightInfoList []PddFlightCallbackConfirmOrderRequestFlightInfoListItem `json:"flight_info_list,omitempty"`
	OutOrderNo *string `json:"out_order_no,omitempty"`
	ParentTravelSn *string `json:"parent_travel_sn,omitempty"`
	PassengerInfoList []PddFlightCallbackConfirmOrderRequestPassengerInfoListItem `json:"passenger_info_list,omitempty"`
	TicketStatus *int `json:"ticket_status,omitempty"`
	TicketTime *string `json:"ticket_time,omitempty"`
	TotalAirportTax *int64 `json:"total_airport_tax,omitempty"`
	TotalFuelTax *int64 `json:"total_fuel_tax,omitempty"`
	TotalPay *int64 `json:"total_pay,omitempty"`
	TotalSettlePrice *int64 `json:"total_settle_price,omitempty"`
	TraceId *string `json:"trace_id,omitempty"`
}

func (r *PddFlightCallbackConfirmOrderRequest) GetType() string { return "pdd.flight.callback.confirm.order" }

func (r *PddFlightCallbackConfirmOrderRequest) GetPlatform() int { return 1 }

func (r *PddFlightCallbackConfirmOrderRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "error_code", r.ErrorCode)
	pop.SetParam(m, "error_msg", r.ErrorMsg)
	pop.SetParam(m, "flight_info_list", r.FlightInfoList)
	pop.SetParam(m, "out_order_no", r.OutOrderNo)
	pop.SetParam(m, "parent_travel_sn", r.ParentTravelSn)
	pop.SetParam(m, "passenger_info_list", r.PassengerInfoList)
	pop.SetParam(m, "ticket_status", r.TicketStatus)
	pop.SetParam(m, "ticket_time", r.TicketTime)
	pop.SetParam(m, "total_airport_tax", r.TotalAirportTax)
	pop.SetParam(m, "total_fuel_tax", r.TotalFuelTax)
	pop.SetParam(m, "total_pay", r.TotalPay)
	pop.SetParam(m, "total_settle_price", r.TotalSettlePrice)
	pop.SetParam(m, "trace_id", r.TraceId)
	return m
}

type PddFlightCallbackConfirmOrderRequestFlightInfoListItem struct {
	ArrivalAirportCode *string `json:"arrival_airport_code,omitempty"`
	ArrivalDateTime *string `json:"arrival_date_time,omitempty"`
	ArrivalTerminal *string `json:"arrival_terminal,omitempty"`
	CabinInfoList []PddFlightCallbackConfirmOrderRequestFlightInfoListItemCabinInfoListItem `json:"cabin_info_list,omitempty"`
	CarrierCode *string `json:"carrier_code,omitempty"`
	DepartureAirportCode *string `json:"departure_airport_code,omitempty"`
	DepartureDateTime *string `json:"departure_date_time,omitempty"`
	DepartureTerminal *string `json:"departure_terminal,omitempty"`
	FlightNo *string `json:"flight_no,omitempty"`
	OperateCarrierCode *string `json:"operate_carrier_code,omitempty"`
	OperateFlightNo *string `json:"operate_flight_no,omitempty"`
	SegmentNo *int `json:"segment_no,omitempty"`
	SequenceNo *int `json:"sequence_no,omitempty"`
	Shared *bool `json:"shared,omitempty"`
}

type PddFlightCallbackConfirmOrderRequestFlightInfoListItemCabinInfoListItem struct {
	PassengerType *string `json:"passenger_type,omitempty"`
	SubClass *string `json:"sub_class,omitempty"`
}

type PddFlightCallbackConfirmOrderRequestPassengerInfoListItem struct {
	AirportTax *int64 `json:"airport_tax,omitempty"`
	FuelTax *int64 `json:"fuel_tax,omitempty"`
	IdentityNo *string `json:"identity_no,omitempty"`
	IdentityType *string `json:"identity_type,omitempty"`
	Name *string `json:"name,omitempty"`
	OutSubOrderNo *string `json:"out_sub_order_no,omitempty"`
	Pay *int64 `json:"pay,omitempty"`
	Pnr *string `json:"pnr,omitempty"`
	SettlePrice *int64 `json:"settle_price,omitempty"`
	TicketNo *string `json:"ticket_no,omitempty"`
	TravelSn *string `json:"travel_sn,omitempty"`
}
