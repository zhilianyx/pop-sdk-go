package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddServiceMailBizactionNotifyRequest struct {
	pop.BaseRequest
	Request *PddServiceMailBizactionNotifyRequestRequest `json:"request,omitempty"`
}

func (r *PddServiceMailBizactionNotifyRequest) GetType() string { return "pdd.service.mail.bizaction.notify" }

func (r *PddServiceMailBizactionNotifyRequest) GetPlatform() int { return 1 }

func (r *PddServiceMailBizactionNotifyRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddServiceMailBizactionNotifyRequestRequest struct {
	Attributes *string `json:"attributes,omitempty"`
	BizAction *string `json:"bizAction,omitempty"`
	BizActionDesc *string `json:"bizActionDesc,omitempty"`
	CancelOrRejectReason *string `json:"cancelOrRejectReason,omitempty"`
	CheckImageUrlList []*string `json:"checkImageUrlList,omitempty"`
	CheckPrice *int `json:"checkPrice,omitempty"`
	CheckPriceType *string `json:"checkPriceType,omitempty"`
	CheckWeight *int `json:"checkWeight,omitempty"`
	ConfirmReceiverInfo *PddServiceMailBizactionNotifyRequestRequestConfirmReceiverInfo `json:"confirmReceiverInfo,omitempty"`
	ConfirmSenderInfo *PddServiceMailBizactionNotifyRequestRequestConfirmSenderInfo `json:"confirmSenderInfo,omitempty"`
	EndTime *string `json:"endTime,omitempty"`
	ExecuteTime *string `json:"executeTime,omitempty"`
	ExpressBoxCode *string `json:"expressBoxCode,omitempty"`
	ExpressCode *string `json:"expressCode,omitempty"`
	FreightPrice *int `json:"freightPrice,omitempty"`
	Height *int `json:"height,omitempty"`
	InsurancePrice *int `json:"insurancePrice,omitempty"`
	InsuranceValue *int `json:"insuranceValue,omitempty"`
	Length *int `json:"length,omitempty"`
	MailNo *string `json:"mailNo,omitempty"`
	MailOrderSn *string `json:"mailOrderSn,omitempty"`
	ModifyReceiverInfo *PddServiceMailBizactionNotifyRequestRequestModifyReceiverInfo `json:"modifyReceiverInfo,omitempty"`
	OtherPrice *int `json:"otherPrice,omitempty"`
	PackagePrice *int `json:"packagePrice,omitempty"`
	PayPrice *int `json:"payPrice,omitempty"`
	PickCode *string `json:"pickCode,omitempty"`
	PostType *string `json:"postType,omitempty"`
	PostmanCode *string `json:"postmanCode,omitempty"`
	PostmanName *string `json:"postmanName,omitempty"`
	PostmanPhone *string `json:"postmanPhone,omitempty"`
	ReCheckWeight *bool `json:"reCheckWeight,omitempty"`
	ReasonCode *string `json:"reasonCode,omitempty"`
	RetentionReason *string `json:"retentionReason,omitempty"`
	StartTime *string `json:"startTime,omitempty"`
	Width *int `json:"width,omitempty"`
}

type PddServiceMailBizactionNotifyRequestRequestConfirmReceiverInfo struct {
	AddrDetail *string `json:"addrDetail,omitempty"`
	AreaName *string `json:"areaName,omitempty"`
	CityName *string `json:"cityName,omitempty"`
	ContactName *string `json:"contactName,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	ProvName *string `json:"provName,omitempty"`
	StreetName *string `json:"streetName,omitempty"`
	Telephone *string `json:"telephone,omitempty"`
}

type PddServiceMailBizactionNotifyRequestRequestConfirmSenderInfo struct {
	AddrDetail *string `json:"addrDetail,omitempty"`
	AreaName *string `json:"areaName,omitempty"`
	CityName *string `json:"cityName,omitempty"`
	ContactName *string `json:"contactName,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	ProvName *string `json:"provName,omitempty"`
	StreetName *string `json:"streetName,omitempty"`
	Telephone *string `json:"telephone,omitempty"`
}

type PddServiceMailBizactionNotifyRequestRequestModifyReceiverInfo struct {
	AddrDetail *string `json:"addrDetail,omitempty"`
	AreaName *string `json:"areaName,omitempty"`
	CityName *string `json:"cityName,omitempty"`
	ContactName *string `json:"contactName,omitempty"`
	Mobile *string `json:"mobile,omitempty"`
	ProvName *string `json:"provName,omitempty"`
	StreetName *string `json:"streetName,omitempty"`
	Telephone *string `json:"telephone,omitempty"`
}
