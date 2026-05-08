package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddFdsOrderGetRequest struct {
	pop.BaseRequest
	ParamFdsOrderGetRequest *PddFdsOrderGetRequestParamFdsOrderGetRequest `json:"param_fds_order_get_request,omitempty"`
}

func (r *PddFdsOrderGetRequest) GetType() string { return "pdd.fds.order.get" }

func (r *PddFdsOrderGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "param_fds_order_get_request", r.ParamFdsOrderGetRequest)
	return m
}

type PddFdsOrderGetRequestParamFdsOrderGetRequest struct {
	MallMaskId *string `json:"mall_mask_id,omitempty"`
	OrderMaskSn *string `json:"order_mask_sn,omitempty"`
}
