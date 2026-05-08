package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkPidMediaidBindResponse struct {
	pop.PopBaseResponse
	PIdBindResponse *PddDdkPidMediaidBindResponsePIdBindResponse `json:"p_id_bind_response,omitempty"`
}

type PddDdkPidMediaidBindResponsePIdBindResponse struct {
	Result *PddDdkPidMediaidBindResponsePIdBindResponseResult `json:"result,omitempty"`
}

type PddDdkPidMediaidBindResponsePIdBindResponseResult struct {
	Msg *string `json:"msg,omitempty"`
	Result *bool `json:"result,omitempty"`
}
