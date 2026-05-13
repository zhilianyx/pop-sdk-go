package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkCmsPromUrlGenerateRequest struct {
	pop.BaseRequest
	ChannelType *int `json:"channel_type,omitempty"`
	CountryRegionCode *int `json:"country_region_code,omitempty"`
	CustomParameters *string `json:"custom_parameters,omitempty"`
	GenerateMobile *bool `json:"generate_mobile,omitempty"`
	GenerateSchemaUrl *bool `json:"generate_schema_url,omitempty"`
	GenerateShortUrl *bool `json:"generate_short_url,omitempty"`
	GenerateWeApp *bool `json:"generate_we_app,omitempty"`
	Keyword *string `json:"keyword,omitempty"`
	LanguageCode *string `json:"language_code,omitempty"`
	MultiGroup *bool `json:"multi_group,omitempty"`
	PIdList []*string `json:"p_id_list,omitempty"`
}

func (r *PddDdkCmsPromUrlGenerateRequest) GetType() string { return "pdd.ddk.cms.prom.url.generate" }

func (r *PddDdkCmsPromUrlGenerateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "channel_type", r.ChannelType)
	pop.SetParam(m, "country_region_code", r.CountryRegionCode)
	pop.SetParam(m, "custom_parameters", r.CustomParameters)
	pop.SetParam(m, "generate_mobile", r.GenerateMobile)
	pop.SetParam(m, "generate_schema_url", r.GenerateSchemaUrl)
	pop.SetParam(m, "generate_short_url", r.GenerateShortUrl)
	pop.SetParam(m, "generate_we_app", r.GenerateWeApp)
	pop.SetParam(m, "keyword", r.Keyword)
	pop.SetParam(m, "language_code", r.LanguageCode)
	pop.SetParam(m, "multi_group", r.MultiGroup)
	pop.SetParam(m, "p_id_list", r.PIdList)
	return m
}
