package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOauthGoodsZsUnitUrlGenRequest struct {
	pop.BaseRequest
	CustomParameters *string `json:"custom_parameters,omitempty"`
	GenerateSchemaUrl *bool `json:"generate_schema_url,omitempty"`
	Pid *string `json:"pid,omitempty"`
	SourceUrl *string `json:"source_url,omitempty"`
	GenerateWeAppLongLink *bool `json:"generate_we_app_long_link,omitempty"`
	GenerateShortLink *bool `json:"generate_short_link,omitempty"`
}

func (r *PddDdkOauthGoodsZsUnitUrlGenRequest) GetType() string { return "pdd.ddk.oauth.goods.zs.unit.url.gen" }

func (r *PddDdkOauthGoodsZsUnitUrlGenRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "custom_parameters", r.CustomParameters)
	pop.SetParam(m, "generate_schema_url", r.GenerateSchemaUrl)
	pop.SetParam(m, "pid", r.Pid)
	pop.SetParam(m, "source_url", r.SourceUrl)
	pop.SetParam(m, "generate_we_app_long_link", r.GenerateWeAppLongLink)
	pop.SetParam(m, "generate_short_link", r.GenerateShortLink)
	return m
}
