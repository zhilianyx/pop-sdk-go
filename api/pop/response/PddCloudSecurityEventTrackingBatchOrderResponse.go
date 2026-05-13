package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudSecurityEventTrackingBatchOrderResponse struct {
	pop.PopBaseResponse
	Response *PddCloudSecurityEventTrackingBatchOrderResponseResponse `json:"response,omitempty"`
}

type PddCloudSecurityEventTrackingBatchOrderResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMessage *string `json:"errorMessage,omitempty"`
	Success *bool `json:"success,omitempty"`
}
