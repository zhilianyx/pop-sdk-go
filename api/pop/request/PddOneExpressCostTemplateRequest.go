package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOneExpressCostTemplateRequest struct {
	pop.BaseRequest
	CostTemplateId *int64 `json:"cost_template_id,omitempty"`
}

func (r *PddOneExpressCostTemplateRequest) GetType() string { return "pdd.one.express.cost.template" }

func (r *PddOneExpressCostTemplateRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cost_template_id", r.CostTemplateId)
	return m
}
