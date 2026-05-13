package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTrainCallbackChangeReserveRequest struct {
	pop.BaseRequest
	ArriveDate *string `json:"arrive_date,omitempty"`
	ArriveStation *string `json:"arrive_station,omitempty"`
	ArriveTime *string `json:"arrive_time,omitempty"`
	ChangeFeeRate *string `json:"change_fee_rate,omitempty"`
	ChangeFeeTotal *int64 `json:"change_fee_total,omitempty"`
	ChangePay *int64 `json:"change_pay,omitempty"`
	ChangeRefund *int64 `json:"change_refund,omitempty"`
	Code *int `json:"code,omitempty"`
	CrhOrderId *string `json:"crh_order_id,omitempty"`
	DepartDate *string `json:"depart_date,omitempty"`
	DepartStation *string `json:"depart_station,omitempty"`
	DepartTime *string `json:"depart_time,omitempty"`
	ExtChangeFeeTotal *int64 `json:"ext_change_fee_total,omitempty"`
	ExtChangeRate *string `json:"ext_change_rate,omitempty"`
	Msg *string `json:"msg,omitempty"`
	NewPassengers []PddTrainCallbackChangeReserveRequestNewPassengersItem `json:"new_passengers,omitempty"`
	OrderId *string `json:"order_id,omitempty"`
	PayLimitTime *string `json:"pay_limit_time,omitempty"`
	PddOrderId *string `json:"pdd_order_id,omitempty"`
	RequestId *string `json:"request_id,omitempty"`
	TrainNo *string `json:"train_no,omitempty"`
	UseIdCardIn *int `json:"use_id_card_in,omitempty"`
	VendorTime *string `json:"vendor_time,omitempty"`
}

func (r *PddTrainCallbackChangeReserveRequest) GetType() string { return "pdd.train.callback.change.reserve" }

func (r *PddTrainCallbackChangeReserveRequest) GetPlatform() int { return 1 }

func (r *PddTrainCallbackChangeReserveRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "arrive_date", r.ArriveDate)
	pop.SetParam(m, "arrive_station", r.ArriveStation)
	pop.SetParam(m, "arrive_time", r.ArriveTime)
	pop.SetParam(m, "change_fee_rate", r.ChangeFeeRate)
	pop.SetParam(m, "change_fee_total", r.ChangeFeeTotal)
	pop.SetParam(m, "change_pay", r.ChangePay)
	pop.SetParam(m, "change_refund", r.ChangeRefund)
	pop.SetParam(m, "code", r.Code)
	pop.SetParam(m, "crh_order_id", r.CrhOrderId)
	pop.SetParam(m, "depart_date", r.DepartDate)
	pop.SetParam(m, "depart_station", r.DepartStation)
	pop.SetParam(m, "depart_time", r.DepartTime)
	pop.SetParam(m, "ext_change_fee_total", r.ExtChangeFeeTotal)
	pop.SetParam(m, "ext_change_rate", r.ExtChangeRate)
	pop.SetParam(m, "msg", r.Msg)
	pop.SetParam(m, "new_passengers", r.NewPassengers)
	pop.SetParam(m, "order_id", r.OrderId)
	pop.SetParam(m, "pay_limit_time", r.PayLimitTime)
	pop.SetParam(m, "pdd_order_id", r.PddOrderId)
	pop.SetParam(m, "request_id", r.RequestId)
	pop.SetParam(m, "train_no", r.TrainNo)
	pop.SetParam(m, "use_id_card_in", r.UseIdCardIn)
	pop.SetParam(m, "vendor_time", r.VendorTime)
	return m
}

type PddTrainCallbackChangeReserveRequestNewPassengersItem struct {
	ChangeFee *int64 `json:"change_fee,omitempty"`
	ChangeFeeRate *string `json:"change_fee_rate,omitempty"`
	ChangePay *int64 `json:"change_pay,omitempty"`
	ChangeRefund *int64 `json:"change_refund,omitempty"`
	CoachName *string `json:"coach_name,omitempty"`
	CoachNo *string `json:"coach_no,omitempty"`
	ExtChangeFee *int64 `json:"ext_change_fee,omitempty"`
	ExtChangeRate *string `json:"ext_change_rate,omitempty"`
	Name *string `json:"name,omitempty"`
	NewSubOrderId *string `json:"new_sub_order_id,omitempty"`
	NewSubPddOrderId *string `json:"new_sub_pdd_order_id,omitempty"`
	OldSubOrderId *string `json:"old_sub_order_id,omitempty"`
	OldSubPddOrderId *string `json:"old_sub_pdd_order_id,omitempty"`
	SeatName *string `json:"seat_name,omitempty"`
	SeatType *int `json:"seat_type,omitempty"`
	SubCrhOrderId *string `json:"sub_crh_order_id,omitempty"`
	TicketPrice *int64 `json:"ticket_price,omitempty"`
}
