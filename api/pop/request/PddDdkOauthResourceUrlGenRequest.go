package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOauthResourceUrlGenRequest struct {
	pop.BaseRequest
	CustomParameters *string `json:"custom_parameters,omitempty"`
	GenerateSchemaUrl *bool `json:"generate_schema_url,omitempty"`
	GenerateWeApp *bool `json:"generate_we_app,omitempty"`
	Pid *string `json:"pid,omitempty"`
	ResourceType *int `json:"resource_type,omitempty"`
	Url *string `json:"url,omitempty"`
}

func (r *PddDdkOauthResourceUrlGenRequest) GetType() string { return "pdd.ddk.oauth.resource.url.gen" }

func (r *PddDdkOauthResourceUrlGenRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "custom_parameters", r.CustomParameters)
	pop.SetParam(m, "generate_schema_url", r.GenerateSchemaUrl)
	pop.SetParam(m, "generate_we_app", r.GenerateWeApp)
	pop.SetParam(m, "pid", r.Pid)
	pop.SetParam(m, "resource_type", r.ResourceType)
	pop.SetParam(m, "url", r.Url)
	return m
}
