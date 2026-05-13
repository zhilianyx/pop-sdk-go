package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddFdsOrderListGetRequest struct {
	pop.BaseRequest
	ParamFdsOrderListGetRequest *PddFdsOrderListGetRequestParamFdsOrderListGetRequest `json:"param_fds_order_list_get_request,omitempty"`
}

func (r *PddFdsOrderListGetRequest) GetType() string { return "pdd.fds.order.list.get" }

func (r *PddFdsOrderListGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "param_fds_order_list_get_request", r.ParamFdsOrderListGetRequest)
	return m
}

type PddFdsOrderListGetRequestParamFdsOrderListGetRequest struct {
	EndUpdatedTime *int64 `json:"end_updated_time,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	StartUpdatedTime *int64 `json:"start_updated_time,omitempty"`
}
