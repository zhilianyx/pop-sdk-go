package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddServiceAftersalesBizactionNotifyRequest struct {
	pop.BaseRequest
	Request *PddServiceAftersalesBizactionNotifyRequestRequest `json:"request,omitempty"`
}

func (r *PddServiceAftersalesBizactionNotifyRequest) GetType() string { return "pdd.service.aftersales.bizaction.notify" }

func (r *PddServiceAftersalesBizactionNotifyRequest) GetPlatform() int { return 1 }

func (r *PddServiceAftersalesBizactionNotifyRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddServiceAftersalesBizactionNotifyRequestRequest struct {
	AdditionalFees *PddServiceAftersalesBizactionNotifyRequestRequestAdditionalFees `json:"additionalFees,omitempty"`
	AppointServEndTime *string `json:"appointServEndTime,omitempty"`
	AppointServTime *string `json:"appointServTime,omitempty"`
	AttachUrl []PddServiceAftersalesBizactionNotifyRequestRequestAttachUrlItem `json:"attachUrl,omitempty"`
	Attributes *string `json:"attributes,omitempty"`
	BizDetailDesc *string `json:"bizDetailDesc,omitempty"`
	BizStatus *string `json:"bizStatus,omitempty"`
	CheckPrice *int `json:"checkPrice,omitempty"`
	ExecuteTime *string `json:"executeTime,omitempty"`
	ServOrderSn *string `json:"servOrderSn,omitempty"`
}

type PddServiceAftersalesBizactionNotifyRequestRequestAdditionalFees struct {
	AdditionalFeeAmount *int `json:"additionalFeeAmount,omitempty"`
	AdditionalFeeList []PddServiceAftersalesBizactionNotifyRequestRequestAdditionalFeesAdditionalFeeListItem `json:"additionalFeeList,omitempty"`
}

type PddServiceAftersalesBizactionNotifyRequestRequestAdditionalFeesAdditionalFeeListItem struct {
	AdditionalFeeName *string `json:"additionalFeeName,omitempty"`
	FeeAmount *int `json:"feeAmount,omitempty"`
}

type PddServiceAftersalesBizactionNotifyRequestRequestAttachUrlItem struct {
	Name *string `json:"name,omitempty"`
	Url *string `json:"url,omitempty"`
}
