package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPromotionLimitedActivityCancelResponse struct {
	pop.PopBaseResponse
	Result *bool `json:"result,omitempty"`
}
