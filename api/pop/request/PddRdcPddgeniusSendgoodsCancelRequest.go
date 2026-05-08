package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddRdcPddgeniusSendgoodsCancelRequest struct {
	pop.BaseRequest
	Param *PddRdcPddgeniusSendgoodsCancelRequestParam `json:"param,omitempty"`
}

func (r *PddRdcPddgeniusSendgoodsCancelRequest) GetType() string { return "pdd.rdc.pddgenius.sendgoods.cancel" }

func (r *PddRdcPddgeniusSendgoodsCancelRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "param", r.Param)
	return m
}

type PddRdcPddgeniusSendgoodsCancelRequestParam struct {
	FailReasonCode *int `json:"fail_reason_code,omitempty"`
	Msg *string `json:"msg,omitempty"`
	OperateTime *int64 `json:"operate_time,omitempty"`
	RefundFee *int `json:"refund_fee,omitempty"`
	RefundId *int64 `json:"refund_id,omitempty"`
	Status *string `json:"status,omitempty"`
	Tid *string `json:"tid,omitempty"`
}
