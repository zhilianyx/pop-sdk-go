package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddPromotionLimitedActivityCancelResponse struct {
	pop.PopBaseResponse
	Result *bool `json:"result,omitempty"`
}
