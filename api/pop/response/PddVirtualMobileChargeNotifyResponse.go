package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddVirtualMobileChargeNotifyResponse struct {
	pop.PopBaseResponse
	MobileChargeNotifyResponse *PddVirtualMobileChargeNotifyResponseMobileChargeNotifyResponse `json:"mobile_charge_notify_response,omitempty"`
}

type PddVirtualMobileChargeNotifyResponseMobileChargeNotifyResponse struct {
	Success *bool `json:"success,omitempty"`
}
