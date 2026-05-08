package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkOauthCmsPromUrlGenerateRequest struct {
	pop.BaseRequest
	ChannelType *int `json:"channel_type,omitempty"`
	CustomParameters *string `json:"custom_parameters,omitempty"`
	GenerateMobile *bool `json:"generate_mobile,omitempty"`
	GenerateSchemaUrl *bool `json:"generate_schema_url,omitempty"`
	GenerateShortUrl *bool `json:"generate_short_url,omitempty"`
	GenerateWeApp *bool `json:"generate_we_app,omitempty"`
	Keyword *string `json:"keyword,omitempty"`
	MultiGroup *bool `json:"multi_group,omitempty"`
	PIdList []*string `json:"p_id_list,omitempty"`
}

func (r *PddDdkOauthCmsPromUrlGenerateRequest) GetType() string { return "pdd.ddk.oauth.cms.prom.url.generate" }

func (r *PddDdkOauthCmsPromUrlGenerateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "channel_type", r.ChannelType)
	pop.SetParam(m, "custom_parameters", r.CustomParameters)
	pop.SetParam(m, "generate_mobile", r.GenerateMobile)
	pop.SetParam(m, "generate_schema_url", r.GenerateSchemaUrl)
	pop.SetParam(m, "generate_short_url", r.GenerateShortUrl)
	pop.SetParam(m, "generate_we_app", r.GenerateWeApp)
	pop.SetParam(m, "keyword", r.Keyword)
	pop.SetParam(m, "multi_group", r.MultiGroup)
	pop.SetParam(m, "p_id_list", r.PIdList)
	return m
}
