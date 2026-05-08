package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryReceiptCreateResponse struct {
	pop.PopBaseResponse
	Response *PddLogisticsOnlinedeliveryReceiptCreateResponseResponse `json:"response,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptCreateResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddLogisticsOnlinedeliveryReceiptCreateResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptCreateResponseResponseResult struct {
	ReceiptBatchCreateResultList []PddLogisticsOnlinedeliveryReceiptCreateResponseResponseResultReceiptBatchCreateResultListItem `json:"receiptBatchCreateResultList,omitempty"`
}

type PddLogisticsOnlinedeliveryReceiptCreateResponseResponseResultReceiptBatchCreateResultListItem struct {
	DeliveryReceiptSn *string `json:"deliveryReceiptSn,omitempty"`
	Message *string `json:"message,omitempty"`
	OrderSn *string `json:"orderSn,omitempty"`
	PackageHintCode *string `json:"packageHintCode,omitempty"`
	PrintData *string `json:"printData,omitempty"`
	Success *bool `json:"success,omitempty"`
	WaybillCode *string `json:"waybillCode,omitempty"`
}
