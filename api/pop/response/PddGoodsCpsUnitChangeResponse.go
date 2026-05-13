package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddGoodsCpsUnitChangeResponse struct {
	pop.PopBaseResponse
	IsChangeSuccess *bool `json:"is_change_success,omitempty"`
}
