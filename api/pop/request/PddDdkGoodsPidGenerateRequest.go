package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkGoodsPidGenerateRequest struct {
	pop.BaseRequest
	Number *int64 `json:"number,omitempty"`
	PIdNameList []*string `json:"p_id_name_list,omitempty"`
	MediaId *int64 `json:"media_id,omitempty"`
}

func (r *PddDdkGoodsPidGenerateRequest) GetType() string { return "pdd.ddk.goods.pid.generate" }

func (r *PddDdkGoodsPidGenerateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "number", r.Number)
	pop.SetParam(m, "p_id_name_list", r.PIdNameList)
	pop.SetParam(m, "media_id", r.MediaId)
	return m
}
