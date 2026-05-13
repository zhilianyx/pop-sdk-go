package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTrainCallbackReserveRequest struct {
	pop.BaseRequest
	ArriveDate *string `json:"arrive_date,omitempty"`
	ArriveStation *string `json:"arrive_station,omitempty"`
	ArriveTime *string `json:"arrive_time,omitempty"`
	Code *int64 `json:"code,omitempty"`
	CrhOrder *string `json:"crh_order,omitempty"`
	DepartDate *string `json:"depart_date,omitempty"`
	DepartStation *string `json:"depart_station,omitempty"`
	DepartTime *string `json:"depart_time,omitempty"`
	Msg *string `json:"msg,omitempty"`
	OrderId *string `json:"order_id,omitempty"`
	Passengers []PddTrainCallbackReserveRequestPassengersItem `json:"passengers,omitempty"`
	PayLimitTime *string `json:"pay_limit_time,omitempty"`
	PddOrderId *string `json:"pdd_order_id,omitempty"`
	RequestId *string `json:"request_id,omitempty"`
	TrainNo *string `json:"train_no,omitempty"`
	UseIdCardIn *int `json:"use_id_card_in,omitempty"`
	VendorTime *string `json:"vendor_time,omitempty"`
}

func (r *PddTrainCallbackReserveRequest) GetType() string { return "pdd.train.callback.reserve" }

func (r *PddTrainCallbackReserveRequest) GetPlatform() int { return 1 }

func (r *PddTrainCallbackReserveRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "arrive_date", r.ArriveDate)
	pop.SetParam(m, "arrive_station", r.ArriveStation)
	pop.SetParam(m, "arrive_time", r.ArriveTime)
	pop.SetParam(m, "code", r.Code)
	pop.SetParam(m, "crh_order", r.CrhOrder)
	pop.SetParam(m, "depart_date", r.DepartDate)
	pop.SetParam(m, "depart_station", r.DepartStation)
	pop.SetParam(m, "depart_time", r.DepartTime)
	pop.SetParam(m, "msg", r.Msg)
	pop.SetParam(m, "order_id", r.OrderId)
	pop.SetParam(m, "passengers", r.Passengers)
	pop.SetParam(m, "pay_limit_time", r.PayLimitTime)
	pop.SetParam(m, "pdd_order_id", r.PddOrderId)
	pop.SetParam(m, "request_id", r.RequestId)
	pop.SetParam(m, "train_no", r.TrainNo)
	pop.SetParam(m, "use_id_card_in", r.UseIdCardIn)
	pop.SetParam(m, "vendor_time", r.VendorTime)
	return m
}

type PddTrainCallbackReserveRequestPassengersItem struct {
	CardNo *string `json:"card_no,omitempty"`
	CardType *string `json:"card_type,omitempty"`
	CoachName *string `json:"coach_name,omitempty"`
	Name *string `json:"name,omitempty"`
	SeatName *string `json:"seat_name,omitempty"`
	SeatType *int `json:"seat_type,omitempty"`
	SubCrhOrder *string `json:"sub_crh_order,omitempty"`
	SubOrderId *string `json:"sub_order_id,omitempty"`
	SubPddOrderId *string `json:"sub_pdd_order_id,omitempty"`
	TicketPrice *int64 `json:"ticket_price,omitempty"`
	TicketType *int `json:"ticket_type,omitempty"`
	IsChooseSeat *int `json:"is_choose_seat,omitempty"`
}
