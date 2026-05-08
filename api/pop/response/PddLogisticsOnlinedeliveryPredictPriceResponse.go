package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsOnlinedeliveryPredictPriceResponse struct {
	pop.PopBaseResponse
	Response *PddLogisticsOnlinedeliveryPredictPriceResponseResponse `json:"response,omitempty"`
}

type PddLogisticsOnlinedeliveryPredictPriceResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddLogisticsOnlinedeliveryPredictPriceResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddLogisticsOnlinedeliveryPredictPriceResponseResponseResult struct {
	NeedCount *int `json:"needCount,omitempty"`
	NextStageBasePrice *int64 `json:"nextStageBasePrice,omitempty"`
	NextStageBasePriceStr *string `json:"nextStageBasePriceStr,omitempty"`
	PriceDetail []PddLogisticsOnlinedeliveryPredictPriceResponseResponseResultPriceDetailItem `json:"priceDetail,omitempty"`
	TotalPrice *int64 `json:"totalPrice,omitempty"`
	TotalPriceStr *string `json:"totalPriceStr,omitempty"`
}

type PddLogisticsOnlinedeliveryPredictPriceResponseResponseResultPriceDetailItem struct {
	AdditionalCalculatePrice *int64 `json:"additionalCalculatePrice,omitempty"`
	AdditionalCalculatePriceStr *string `json:"additionalCalculatePriceStr,omitempty"`
	AdditionalCount *int `json:"additionalCount,omitempty"`
	AdditionalWeightPrice *int64 `json:"additionalWeightPrice,omitempty"`
	AdditionalWeightPriceStr *string `json:"additionalWeightPriceStr,omitempty"`
	FirstWeightPrice *int64 `json:"firstWeightPrice,omitempty"`
	FirstWeightPriceStr *string `json:"firstWeightPriceStr,omitempty"`
	OrderSn *string `json:"orderSn,omitempty"`
	ReceiverProvince *string `json:"receiverProvince,omitempty"`
	SecondAdditionalCount *int `json:"secondAdditionalCount,omitempty"`
	SecondAdditionalWeightPrice *int64 `json:"secondAdditionalWeightPrice,omitempty"`
	SecondAdditionalWeightPriceStr *string `json:"secondAdditionalWeightPriceStr,omitempty"`
	SenderProvince *string `json:"senderProvince,omitempty"`
	SumPrice *int64 `json:"sumPrice,omitempty"`
	SumPriceStr *string `json:"sumPriceStr,omitempty"`
	TotalWeight *int `json:"totalWeight,omitempty"`
}
