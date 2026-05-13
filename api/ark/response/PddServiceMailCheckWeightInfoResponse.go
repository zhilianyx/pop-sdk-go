package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddServiceMailCheckWeightInfoResponse struct {
	pop.PopBaseResponse
	Response *PddServiceMailCheckWeightInfoResponseResponse `json:"response,omitempty"`
}

type PddServiceMailCheckWeightInfoResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Flag *bool `json:"flag,omitempty"`
}
