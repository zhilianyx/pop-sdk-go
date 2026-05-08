package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTicketSkuRuleEditResponse struct {
	pop.PopBaseResponse
	Response *PddTicketSkuRuleEditResponseResponse `json:"response,omitempty"`
}

type PddTicketSkuRuleEditResponseResponse struct {
	RuleId *string `json:"rule_id,omitempty"`
	RuleVersion *string `json:"rule_version,omitempty"`
}
