package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOauthGoodsPidGenerateRequest struct {
	pop.BaseRequest
	MediaId *int64 `json:"media_id,omitempty"`
	Number *int64 `json:"number,omitempty"`
	PIdNameList []*string `json:"p_id_name_list,omitempty"`
}

func (r *PddDdkOauthGoodsPidGenerateRequest) GetType() string { return "pdd.ddk.oauth.goods.pid.generate" }

func (r *PddDdkOauthGoodsPidGenerateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "media_id", r.MediaId)
	pop.SetParam(m, "number", r.Number)
	pop.SetParam(m, "p_id_name_list", r.PIdNameList)
	return m
}
