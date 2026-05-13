package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderNoteUpdateResponse struct {
	pop.PopBaseResponse
	Response *PddOrderNoteUpdateResponseResponse `json:"response,omitempty"`
}

type PddOrderNoteUpdateResponseResponse struct {
	Success *bool `json:"success,omitempty"`
	ErrorCode *int `json:"error_code,omitempty"`
	ErrorMsg *string `json:"error_msg,omitempty"`
}
