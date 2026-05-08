package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPmcAccrueQueryResponse struct {
	pop.PopBaseResponse
	PmcUserGetResponse *PddPmcAccrueQueryResponsePmcUserGetResponse `json:"pmc_user_get_response,omitempty"`
}

type PddPmcAccrueQueryResponsePmcUserGetResponse struct {
	Number *int64 `json:"number,omitempty"`
}
