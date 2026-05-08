package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddVoucherOtaCardPrepareVerificationResponse struct {
	pop.PopBaseResponse
	Response *PddVoucherOtaCardPrepareVerificationResponseResponse `json:"response,omitempty"`
}

type PddVoucherOtaCardPrepareVerificationResponseResponse struct {
	ErrorCode *int `json:"errorCode,omitempty"`
	ErrorMsg *string `json:"errorMsg,omitempty"`
	Result *PddVoucherOtaCardPrepareVerificationResponseResponseResult `json:"result,omitempty"`
	Success *bool `json:"success,omitempty"`
}

type PddVoucherOtaCardPrepareVerificationResponseResponseResult struct {
	CardVo *PddVoucherOtaCardPrepareVerificationResponseResponseResultCardVo `json:"card_vo,omitempty"`
	OrderGoodsVo *PddVoucherOtaCardPrepareVerificationResponseResponseResultOrderGoodsVo `json:"order_goods_vo,omitempty"`
	OrderVo *PddVoucherOtaCardPrepareVerificationResponseResponseResultOrderVo `json:"order_vo,omitempty"`
}

type PddVoucherOtaCardPrepareVerificationResponseResponseResultCardVo struct {
	AvailableEndTime *int64 `json:"available_end_time,omitempty"`
	AvailableStartTime *int64 `json:"available_start_time,omitempty"`
	MaskCardNo *string `json:"mask_card_no,omitempty"`
	RemainTimes *int `json:"remain_times,omitempty"`
	Status *int `json:"status,omitempty"`
	StatusTips *string `json:"status_tips,omitempty"`
	TotalTimes *int `json:"total_times,omitempty"`
}

type PddVoucherOtaCardPrepareVerificationResponseResponseResultOrderGoodsVo struct {
	GoodsName *string `json:"goods_name,omitempty"`
	GoodsNumber *int `json:"goods_number,omitempty"`
	OutGoodsSn *string `json:"out_goods_sn,omitempty"`
	OutSkuSn *string `json:"out_sku_sn,omitempty"`
	Spec *string `json:"spec,omitempty"`
}

type PddVoucherOtaCardPrepareVerificationResponseResponseResultOrderVo struct {
	OrderAmountFen *int64 `json:"order_amount_fen,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}
