package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudprintCustomaresGetRequest struct {
	pop.BaseRequest
	TemplateId *int `json:"template_id,omitempty"`
}

func (r *PddCloudprintCustomaresGetRequest) GetType() string { return "pdd.cloudprint.customares.get" }

func (r *PddCloudprintCustomaresGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "template_id", r.TemplateId)
	return m
}
