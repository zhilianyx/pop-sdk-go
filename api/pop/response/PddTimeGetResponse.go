package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTimeGetResponse struct {
	pop.PopBaseResponse
	TimeGetResponse *PddTimeGetResponseTimeGetResponse `json:"time_get_response,omitempty"`
}

type PddTimeGetResponseTimeGetResponse struct {
	Time *string `json:"time,omitempty"`
}
