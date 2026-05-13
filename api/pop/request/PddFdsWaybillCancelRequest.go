package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFdsWaybillCancelRequest struct {
	pop.BaseRequest
	PddFdsWaybillCancelRequest *PddFdsWaybillCancelRequestInnerPddFdsWaybillCancelRequest `json:"pdd_fds_waybill_cancel_request,omitempty"`
}

func (r *PddFdsWaybillCancelRequest) GetType() string { return "pdd.fds.waybill.cancel" }

func (r *PddFdsWaybillCancelRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "pdd_fds_waybill_cancel_request", r.PddFdsWaybillCancelRequest)
	return m
}

type PddFdsWaybillCancelRequestInnerPddFdsWaybillCancelRequest struct {
	MallMaskId *string `json:"mall_mask_id,omitempty"`
	OrderMaskSn *string `json:"order_mask_sn,omitempty"`
	WaybillCode *string `json:"waybill_code,omitempty"`
	WpCode *string `json:"wp_code,omitempty"`
}
