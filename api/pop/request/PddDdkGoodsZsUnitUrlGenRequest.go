package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkGoodsZsUnitUrlGenRequest struct {
	pop.BaseRequest
	CustomParameters *string `json:"custom_parameters,omitempty"`
	GenerateShortLink *bool `json:"generate_short_link,omitempty"`
	Pid *string `json:"pid,omitempty"`
	SourceUrl *string `json:"source_url,omitempty"`
	GenerateWeAppLongLink *bool `json:"generate_we_app_long_link,omitempty"`
}

func (r *PddDdkGoodsZsUnitUrlGenRequest) GetType() string { return "pdd.ddk.goods.zs.unit.url.gen" }

func (r *PddDdkGoodsZsUnitUrlGenRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "custom_parameters", r.CustomParameters)
	pop.SetParam(m, "generate_short_link", r.GenerateShortLink)
	pop.SetParam(m, "pid", r.Pid)
	pop.SetParam(m, "source_url", r.SourceUrl)
	pop.SetParam(m, "generate_we_app_long_link", r.GenerateWeAppLongLink)
	return m
}
