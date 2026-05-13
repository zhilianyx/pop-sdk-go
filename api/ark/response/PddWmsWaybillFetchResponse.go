package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddWmsWaybillFetchResponse struct {
	pop.PopBaseResponse
	Response *PddWmsWaybillFetchResponseResponse `json:"response,omitempty"`
}

type PddWmsWaybillFetchResponseResponse struct {
	Code *string `json:"code,omitempty"`
	Flag *string `json:"flag,omitempty"`
	Message *string `json:"message,omitempty"`
	PrintData *PddWmsWaybillFetchResponseResponsePrintData `json:"printData,omitempty"`
	TemplateUrl *string `json:"templateUrl,omitempty"`
	WaybillNo *string `json:"waybillNo,omitempty"`
}

type PddWmsWaybillFetchResponseResponsePrintData struct {
	EncryptedData *string `json:"encryptedData,omitempty"`
	Signature *string `json:"signature,omitempty"`
	Ver *string `json:"ver,omitempty"`
}
