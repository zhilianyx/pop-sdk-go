package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderServiceBenefitUpdateResponse struct {
	pop.PopBaseResponse
	ServiceBenefitUpdateResponse *PddOrderServiceBenefitUpdateResponseServiceBenefitUpdateResponse `json:"service_benefit_update_response,omitempty"`
}

type PddOrderServiceBenefitUpdateResponseServiceBenefitUpdateResponse struct {
	Success *bool `json:"success,omitempty"`
}
