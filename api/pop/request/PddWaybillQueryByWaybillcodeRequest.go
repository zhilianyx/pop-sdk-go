package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddWaybillQueryByWaybillcodeRequest struct {
	pop.BaseRequest
	ParamList []PddWaybillQueryByWaybillcodeRequestParamListItem `json:"param_list,omitempty"`
}

func (r *PddWaybillQueryByWaybillcodeRequest) GetType() string { return "pdd.waybill.query.by.waybillcode" }

func (r *PddWaybillQueryByWaybillcodeRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "param_list", r.ParamList)
	return m
}

type PddWaybillQueryByWaybillcodeRequestParamListItem struct {
	ObjectId *string `json:"object_id,omitempty"`
	WaybillCode *string `json:"waybill_code,omitempty"`
	WpCode *string `json:"wp_code,omitempty"`
}
