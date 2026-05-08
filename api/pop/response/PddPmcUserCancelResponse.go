package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPmcUserCancelResponse struct {
	pop.PopBaseResponse
	TmcUserCancelResponse *PddPmcUserCancelResponseTmcUserCancelResponse `json:"tmc_user_cancel_response,omitempty"`
}

type PddPmcUserCancelResponseTmcUserCancelResponse struct {
	IsSuccess *bool `json:"is_success,omitempty"`
}
