package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTicketSkuRuleAddResponse struct {
	pop.PopBaseResponse
	Response *PddTicketSkuRuleAddResponseResponse `json:"response,omitempty"`
}

type PddTicketSkuRuleAddResponseResponse struct {
	RuleId *string `json:"rule_id,omitempty"`
	RuleVersion *string `json:"rule_version,omitempty"`
}
