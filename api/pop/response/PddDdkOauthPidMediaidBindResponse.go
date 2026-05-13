package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOauthPidMediaidBindResponse struct {
	pop.PopBaseResponse
	PIdBindResponse *PddDdkOauthPidMediaidBindResponsePIdBindResponse `json:"p_id_bind_response,omitempty"`
}

type PddDdkOauthPidMediaidBindResponsePIdBindResponse struct {
	Result *PddDdkOauthPidMediaidBindResponsePIdBindResponseResult `json:"result,omitempty"`
}

type PddDdkOauthPidMediaidBindResponsePIdBindResponseResult struct {
	Msg *string `json:"msg,omitempty"`
	Result *bool `json:"result,omitempty"`
}
