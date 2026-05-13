package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttGroupCreateResponse struct {
	pop.PopBaseResponse
	Response *PddKttGroupCreateResponseResponse `json:"response,omitempty"`
}

type PddKttGroupCreateResponseResponse struct {
	ActivityNo *string `json:"activity_no,omitempty"`
	Success *bool `json:"success,omitempty"`
}
