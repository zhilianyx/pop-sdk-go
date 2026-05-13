package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallNotificationTypeShowCheckResponse struct {
	pop.PopBaseResponse
	Result *bool `json:"result,omitempty"`
}
