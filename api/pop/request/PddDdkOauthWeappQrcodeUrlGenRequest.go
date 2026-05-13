package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOauthWeappQrcodeUrlGenRequest struct {
	pop.BaseRequest
	CustomParameters *string `json:"custom_parameters,omitempty"`
	GoodsIdList []*int64 `json:"goods_id_list,omitempty"`
	GoodsSignList []*string `json:"goods_sign_list,omitempty"`
	PId *string `json:"p_id,omitempty"`
	ZsDuoId *int64 `json:"zs_duo_id,omitempty"`
}

func (r *PddDdkOauthWeappQrcodeUrlGenRequest) GetType() string { return "pdd.ddk.oauth.weapp.qrcode.url.gen" }

func (r *PddDdkOauthWeappQrcodeUrlGenRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "custom_parameters", r.CustomParameters)
	pop.SetParam(m, "goods_id_list", r.GoodsIdList)
	pop.SetParam(m, "goods_sign_list", r.GoodsSignList)
	pop.SetParam(m, "p_id", r.PId)
	pop.SetParam(m, "zs_duo_id", r.ZsDuoId)
	return m
}
