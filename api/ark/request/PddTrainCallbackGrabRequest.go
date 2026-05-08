package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainCallbackGrabRequest struct {
	pop.BaseRequest
	ArriveStation *string `json:"arrive_station,omitempty"`
	ArriveStationCode *string `json:"arrive_station_code,omitempty"`
	ArriveTime *string `json:"arrive_time,omitempty"`
	Channel *int `json:"channel,omitempty"`
	Code *int `json:"code,omitempty"`
	CrhOrderId *string `json:"crh_order_id,omitempty"`
	DepartStation *string `json:"depart_station,omitempty"`
	DepartStationCode *string `json:"depart_station_code,omitempty"`
	DepartTime *string `json:"depart_time,omitempty"`
	Distance *string `json:"distance,omitempty"`
	EndTime *string `json:"end_time,omitempty"`
	GateNo *string `json:"gate_no,omitempty"`
	IdCardCheckIn *int `json:"id_card_check_in,omitempty"`
	IsReserveFirst *int `json:"is_reserve_first,omitempty"`
	Msg *string `json:"msg,omitempty"`
	OrderId *string `json:"order_id,omitempty"`
	OrderTicketPrice *int64 `json:"order_ticket_price,omitempty"`
	OrderTime *string `json:"order_time,omitempty"`
	Passengers []PddTrainCallbackGrabRequestPassengersItem `json:"passengers,omitempty"`
	PddOrderId *string `json:"pdd_order_id,omitempty"`
	RequestId *string `json:"request_id,omitempty"`
	TicketNum *int `json:"ticket_num,omitempty"`
	TrainDate *string `json:"train_date,omitempty"`
	TrainNo *string `json:"train_no,omitempty"`
	TravelTime *string `json:"travel_time,omitempty"`
	VendorTime *string `json:"vendor_time,omitempty"`
}

func (r *PddTrainCallbackGrabRequest) GetType() string { return "pdd.train.callback.grab" }

func (r *PddTrainCallbackGrabRequest) GetPlatform() int { return 1 }

func (r *PddTrainCallbackGrabRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "arrive_station", r.ArriveStation)
	pop.SetParam(m, "arrive_station_code", r.ArriveStationCode)
	pop.SetParam(m, "arrive_time", r.ArriveTime)
	pop.SetParam(m, "channel", r.Channel)
	pop.SetParam(m, "code", r.Code)
	pop.SetParam(m, "crh_order_id", r.CrhOrderId)
	pop.SetParam(m, "depart_station", r.DepartStation)
	pop.SetParam(m, "depart_station_code", r.DepartStationCode)
	pop.SetParam(m, "depart_time", r.DepartTime)
	pop.SetParam(m, "distance", r.Distance)
	pop.SetParam(m, "end_time", r.EndTime)
	pop.SetParam(m, "gate_no", r.GateNo)
	pop.SetParam(m, "id_card_check_in", r.IdCardCheckIn)
	pop.SetParam(m, "is_reserve_first", r.IsReserveFirst)
	pop.SetParam(m, "msg", r.Msg)
	pop.SetParam(m, "order_id", r.OrderId)
	pop.SetParam(m, "order_ticket_price", r.OrderTicketPrice)
	pop.SetParam(m, "order_time", r.OrderTime)
	pop.SetParam(m, "passengers", r.Passengers)
	pop.SetParam(m, "pdd_order_id", r.PddOrderId)
	pop.SetParam(m, "request_id", r.RequestId)
	pop.SetParam(m, "ticket_num", r.TicketNum)
	pop.SetParam(m, "train_date", r.TrainDate)
	pop.SetParam(m, "train_no", r.TrainNo)
	pop.SetParam(m, "travel_time", r.TravelTime)
	pop.SetParam(m, "vendor_time", r.VendorTime)
	return m
}

type PddTrainCallbackGrabRequestPassengersItem struct {
	CardNo *string `json:"card_no,omitempty"`
	CardType *string `json:"card_type,omitempty"`
	CoachNo *string `json:"coach_no,omitempty"`
	GateNo *string `json:"gate_no,omitempty"`
	Name *string `json:"name,omitempty"`
	SeatName *string `json:"seat_name,omitempty"`
	SeatNo *string `json:"seat_no,omitempty"`
	SeatType *int `json:"seat_type,omitempty"`
	SeatTypeName *string `json:"seat_type_name,omitempty"`
	Status *int `json:"status,omitempty"`
	SubOrderId *string `json:"sub_order_id,omitempty"`
	SubPddOrderId *string `json:"sub_pdd_order_id,omitempty"`
	TicketPrice *int64 `json:"ticket_price,omitempty"`
	TicketType *int `json:"ticket_type,omitempty"`
}
