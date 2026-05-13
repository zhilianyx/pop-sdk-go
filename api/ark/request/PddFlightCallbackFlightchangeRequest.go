package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFlightCallbackFlightchangeRequest struct {
	pop.BaseRequest
	ChangeEffectTime *string `json:"change_effect_time,omitempty"`
	ChangeType *int `json:"change_type,omitempty"`
	FlightInfo *PddFlightCallbackFlightchangeRequestFlightInfo `json:"flight_info,omitempty"`
	ParentTravelSn *string `json:"parent_travel_sn,omitempty"`
	TraceId *string `json:"trace_id,omitempty"`
	TravelSn []*string `json:"travel_sn,omitempty"`
	Content *string `json:"content,omitempty"`
}

func (r *PddFlightCallbackFlightchangeRequest) GetType() string { return "pdd.flight.callback.flightchange" }

func (r *PddFlightCallbackFlightchangeRequest) GetPlatform() int { return 1 }

func (r *PddFlightCallbackFlightchangeRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "change_effect_time", r.ChangeEffectTime)
	pop.SetParam(m, "change_type", r.ChangeType)
	pop.SetParam(m, "flight_info", r.FlightInfo)
	pop.SetParam(m, "parent_travel_sn", r.ParentTravelSn)
	pop.SetParam(m, "trace_id", r.TraceId)
	pop.SetParam(m, "travel_sn", r.TravelSn)
	pop.SetParam(m, "content", r.Content)
	return m
}

type PddFlightCallbackFlightchangeRequestFlightInfo struct {
	ArrivalAirportCode *string `json:"arrival_airport_code,omitempty"`
	ArrivalDateTime *string `json:"arrival_date_time,omitempty"`
	DepartureAirportCode *string `json:"departure_airport_code,omitempty"`
	DepartureDateTime *string `json:"departure_date_time,omitempty"`
	FlightNo *string `json:"flight_no,omitempty"`
	OriginArrivalDateTime *string `json:"origin_arrival_date_time,omitempty"`
	OriginDepartureDateTime *string `json:"origin_departure_date_time,omitempty"`
	OriginFlightNo *string `json:"origin_flight_no,omitempty"`
}
