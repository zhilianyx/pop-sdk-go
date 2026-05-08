package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainCallbackGrabHbResultRequest struct {
	pop.BaseRequest
	CandidateCrhInfos []PddTrainCallbackGrabHbResultRequestCandidateCrhInfosItem `json:"candidate_crh_infos,omitempty"`
	CandidateCrhNo *string `json:"candidate_crh_no,omitempty"`
	CandidateEndTime *int64 `json:"candidate_end_time,omitempty"`
	Code *int `json:"code,omitempty"`
	Msg *string `json:"msg,omitempty"`
	OrderId *string `json:"order_id,omitempty"`
	PddOrderId *string `json:"pdd_order_id,omitempty"`
	RequestId *string `json:"request_id,omitempty"`
}

func (r *PddTrainCallbackGrabHbResultRequest) GetType() string { return "pdd.train.callback.grab.hb.result" }

func (r *PddTrainCallbackGrabHbResultRequest) GetPlatform() int { return 1 }

func (r *PddTrainCallbackGrabHbResultRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "candidate_crh_infos", r.CandidateCrhInfos)
	pop.SetParam(m, "candidate_crh_no", r.CandidateCrhNo)
	pop.SetParam(m, "candidate_end_time", r.CandidateEndTime)
	pop.SetParam(m, "code", r.Code)
	pop.SetParam(m, "msg", r.Msg)
	pop.SetParam(m, "order_id", r.OrderId)
	pop.SetParam(m, "pdd_order_id", r.PddOrderId)
	pop.SetParam(m, "request_id", r.RequestId)
	return m
}

type PddTrainCallbackGrabHbResultRequestCandidateCrhInfosItem struct {
	ArriveStation *string `json:"arrive_station,omitempty"`
	ArriveTimestamp *int64 `json:"arrive_timestamp,omitempty"`
	DepartStation *string `json:"depart_station,omitempty"`
	DepartTimestamp *int64 `json:"depart_timestamp,omitempty"`
	SeatCodes []*int `json:"seat_codes,omitempty"`
	TrainNo *string `json:"train_no,omitempty"`
}
