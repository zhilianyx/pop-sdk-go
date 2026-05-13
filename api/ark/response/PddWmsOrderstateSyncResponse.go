package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddWmsOrderstateSyncResponse struct {
	pop.PopBaseResponse
	Response *PddWmsOrderstateSyncResponseResponse `json:"response,omitempty"`
}

type PddWmsOrderstateSyncResponseResponse struct {
	Code *string `json:"code,omitempty"`
	Flag *string `json:"flag,omitempty"`
	Message *string `json:"message,omitempty"`
}
