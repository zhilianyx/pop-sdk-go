package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderServiceBenefitUpdateRequest struct {
	pop.BaseRequest
	OperateType *int `json:"operate_type,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OutServiceOrderSn *string `json:"out_service_order_sn,omitempty"`
	PeriodUnit *int `json:"period_unit,omitempty"`
	ServiceEffectEndTime *int64 `json:"service_effect_end_time,omitempty"`
	ServiceEffectStartTime *int64 `json:"service_effect_start_time,omitempty"`
	ServiceObject *int `json:"service_object,omitempty"`
	ServiceObjectSn *string `json:"service_object_sn,omitempty"`
	ServicePeriod *int `json:"service_period,omitempty"`
	ServiceType *int `json:"service_type,omitempty"`
}

func (r *PddOrderServiceBenefitUpdateRequest) GetType() string { return "pdd.order.service.benefit.update" }

func (r *PddOrderServiceBenefitUpdateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "operate_type", r.OperateType)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "out_service_order_sn", r.OutServiceOrderSn)
	pop.SetParam(m, "period_unit", r.PeriodUnit)
	pop.SetParam(m, "service_effect_end_time", r.ServiceEffectEndTime)
	pop.SetParam(m, "service_effect_start_time", r.ServiceEffectStartTime)
	pop.SetParam(m, "service_object", r.ServiceObject)
	pop.SetParam(m, "service_object_sn", r.ServiceObjectSn)
	pop.SetParam(m, "service_period", r.ServicePeriod)
	pop.SetParam(m, "service_type", r.ServiceType)
	return m
}
