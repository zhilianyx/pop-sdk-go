package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddFdsWaybillReturnRequest struct {
	pop.BaseRequest
	ParamFdsWaybillReturnRequest *PddFdsWaybillReturnRequestParamFdsWaybillReturnRequest `json:"param_fds_waybill_return_request,omitempty"`
}

func (r *PddFdsWaybillReturnRequest) GetType() string { return "pdd.fds.waybill.return" }

func (r *PddFdsWaybillReturnRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "param_fds_waybill_return_request", r.ParamFdsWaybillReturnRequest)
	return m
}

type PddFdsWaybillReturnRequestParamFdsWaybillReturnRequest struct {
	MallMaskId *string `json:"mall_mask_id,omitempty"`
	OrderMaskSn *string `json:"order_mask_sn,omitempty"`
	WaybillCode *string `json:"waybill_code,omitempty"`
	WpCode *string `json:"wp_code,omitempty"`
}
