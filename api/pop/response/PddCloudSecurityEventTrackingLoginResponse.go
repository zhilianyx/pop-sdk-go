package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudSecurityEventTrackingLoginResponse struct {
	pop.PopBaseResponse
	Response *PddCloudSecurityEventTrackingLoginResponseResponse `json:"response,omitempty"`
}

type PddCloudSecurityEventTrackingLoginResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMessage *string `json:"errorMessage,omitempty"`
	Success *bool `json:"success,omitempty"`
}
