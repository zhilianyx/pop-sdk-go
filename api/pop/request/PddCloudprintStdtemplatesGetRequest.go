package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddCloudprintStdtemplatesGetRequest struct {
	pop.BaseRequest
	WpCode *string `json:"wp_code,omitempty"`
}

func (r *PddCloudprintStdtemplatesGetRequest) GetType() string { return "pdd.cloudprint.stdtemplates.get" }

func (r *PddCloudprintStdtemplatesGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "wp_code", r.WpCode)
	return m
}
