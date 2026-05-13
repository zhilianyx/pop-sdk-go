package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTicketSkuRuleGetRequest struct {
	pop.BaseRequest
	OutRuleId *string `json:"out_rule_id,omitempty"`
	RuleId *string `json:"rule_id,omitempty"`
}

func (r *PddTicketSkuRuleGetRequest) GetType() string { return "pdd.ticket.sku.rule.get" }

func (r *PddTicketSkuRuleGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "out_rule_id", r.OutRuleId)
	pop.SetParam(m, "rule_id", r.RuleId)
	return m
}
