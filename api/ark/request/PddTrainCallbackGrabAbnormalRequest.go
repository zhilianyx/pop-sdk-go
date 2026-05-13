package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTrainCallbackGrabAbnormalRequest struct {
	pop.BaseRequest
	AbnormalType *int `json:"abnormal_type,omitempty"`
	CandidateCrhNo *string `json:"candidate_crh_no,omitempty"`
	Code *int `json:"code,omitempty"`
	CrhOrderId *string `json:"crh_order_id,omitempty"`
	Msg *string `json:"msg,omitempty"`
	OrderId *string `json:"order_id,omitempty"`
	PddOrderId *string `json:"pdd_order_id,omitempty"`
	RequestId *string `json:"request_id,omitempty"`
}

func (r *PddTrainCallbackGrabAbnormalRequest) GetType() string { return "pdd.train.callback.grab.abnormal" }

func (r *PddTrainCallbackGrabAbnormalRequest) GetPlatform() int { return 1 }

func (r *PddTrainCallbackGrabAbnormalRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "abnormal_type", r.AbnormalType)
	pop.SetParam(m, "candidate_crh_no", r.CandidateCrhNo)
	pop.SetParam(m, "code", r.Code)
	pop.SetParam(m, "crh_order_id", r.CrhOrderId)
	pop.SetParam(m, "msg", r.Msg)
	pop.SetParam(m, "order_id", r.OrderId)
	pop.SetParam(m, "pdd_order_id", r.PddOrderId)
	pop.SetParam(m, "request_id", r.RequestId)
	return m
}
