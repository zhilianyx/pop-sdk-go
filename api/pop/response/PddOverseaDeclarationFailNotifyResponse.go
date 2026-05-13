package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOverseaDeclarationFailNotifyResponse struct {
	pop.PopBaseResponse
	NotifyExceededResponse *PddOverseaDeclarationFailNotifyResponseNotifyExceededResponse `json:"notify_exceeded_response,omitempty"`
}

type PddOverseaDeclarationFailNotifyResponseNotifyExceededResponse struct {
	Result *bool `json:"result,omitempty"`
}
