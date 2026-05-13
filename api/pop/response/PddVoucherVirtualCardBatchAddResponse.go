package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddVoucherVirtualCardBatchAddResponse struct {
	pop.PopBaseResponse
	Response *PddVoucherVirtualCardBatchAddResponseResponse `json:"response,omitempty"`
}

type PddVoucherVirtualCardBatchAddResponseResponse struct {
	Code *int `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
	Result *PddVoucherVirtualCardBatchAddResponseResponseResult `json:"result,omitempty"`
}

type PddVoucherVirtualCardBatchAddResponseResponseResult struct {
	BatchId *int64 `json:"batchId,omitempty"`
	ChargeAddress *string `json:"chargeAddress,omitempty"`
	MallId *int64 `json:"mallId,omitempty"`
	TotalNum *int `json:"totalNum,omitempty"`
}
