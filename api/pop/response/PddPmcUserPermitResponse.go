package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddPmcUserPermitResponse struct {
	pop.PopBaseResponse
	PmcUserPermitResponse *PddPmcUserPermitResponsePmcUserPermitResponse `json:"pmc_user_permit_response,omitempty"`
}

type PddPmcUserPermitResponsePmcUserPermitResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
