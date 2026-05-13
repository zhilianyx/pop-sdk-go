package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddVoucherRealtimeVerifySyncResponse struct {
	pop.PopBaseResponse
	Code *int `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
}
